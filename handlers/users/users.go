// Package users is the admin's user management: who may sign in and which parts of the
// application each user may use. A new user gets a temporary password by e-mail and
// must change it at the first sign-in. Users are deactivated, never deleted, because
// the append-only audit log keeps their IDs.
package users

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/mails"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().OrderByDesc("is_admin").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]map[string]any, 0, len(users))
	for _, u := range users {
		rows = append(rows, row(&u))
	}

	return inertia.Render("Users/Index", inertia.Props{"users": rows, "permissions": models.PermissionOptions()})
}

func row(u *models.User) map[string]any {
	return map[string]any{
		"id": u.ID, "name": u.Name, "email": u.Email, "is_admin": u.IsAdmin,
		"permissions": u.Granted(), "two_factor": u.TwoFactorEnabled(),
		"must_change_password": u.MustChangePassword, "last_login_at": u.LastLoginAt,
		"deactivated_at": u.DeactivatedAt,
	}
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Users/Create", inertia.Props{"permissions": models.PermissionOptions()})
}

type StoreUser struct {
	Name        string   `json:"name"`
	Email       string   `json:"email" transform:"lowercase"`
	Permissions []string `json:"permissions"`
}

func (f *StoreUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Permissions, rule.Max(len(models.AllPermissions())), rule.Each(rule.In(permissionNames()...))),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreUser]()
	if err != nil {
		return web.Fail(err)
	}

	password := access.TemporaryPassword()
	hashed, err := hash.Make(r, password)
	if err != nil {
		return web.Fail(err)
	}
	expires := date.Now(r).Add(access.TemporaryPasswordTTL)
	user := models.User{
		Name: form.Name, Email: form.Email, Password: hashed,
		Permissions:        db.NewJSON(toPermissions(form.Permissions)),
		MustChangePassword: true, PasswordExpiresAt: &expires,
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{
			EntityType: audit.User, EntityID: user.ID, Action: "created", Actor: models.ByUser,
			Diff: map[string]any{"email": user.Email, "permissions": user.Permissions.V},
		})
	})
	// Two admins adding the same address at once: the unique index decides.
	if db.IsUniqueViolation(err) {
		return web.Invalid("email", "Bu e-posta adresiyle bir kullanıcı zaten var.")
	}
	if err != nil {
		return web.Fail(err)
	}

	SendTemporaryPassword(r, &user, password, expires, false)

	return web.RedirectRoute("users.index")
}

// SendTemporaryPassword e-mails user their temporary password and tells the admin how
// it went. It sends at once instead of queueing, so the password is never stored in
// the jobs table. A failed e-mail leaves the user in place; resetting the password
// sends a new one. The password itself never reaches a log.
func SendTemporaryPassword(r *web.Request, user *models.User, password string, expires time.Time, reset bool) {
	admin := r.User[models.User]()
	err := mail.To(user).Send(r, mails.TemporaryPassword{
		Name: user.Name, Email: user.Email, Password: password, Inviter: admin.Name, Reset: reset,
		ExpiresAt: expires.In(istanbul).Format("02.01.2006 15:04"),
	})
	if err != nil {
		slog.ErrorContext(r, "Temporary password e-mail failed.", "user_id", user.ID, "error", err)
		inertia.Flash(r, "error", user.Email+" adresine e-posta gönderilemedi. Şifreyi sıfırlayarak yeniden deneyin.")
		return
	}
	inertia.Flash(r, "toast", "Geçici şifre "+user.Email+" adresine gönderildi.")
}

var istanbul = func() *time.Location {
	loc, err := time.LoadLocation("Europe/Istanbul")
	if err != nil {
		return time.FixedZone("TRT", 3*60*60)
	}
	return loc
}()

func Edit(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	props := row(&user)
	props["self"] = user.ID == r.User[models.User]().ID

	return inertia.Render("Users/Edit", inertia.Props{"user": props, "permissions": models.PermissionOptions()})
}

type UpdateUser struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
	Active      bool     `json:"active"`
}

func (f *UpdateUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Permissions, rule.Max(len(models.AllPermissions())), rule.Each(rule.In(permissionNames()...))),
	)
}

func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateUser]()
	if err != nil {
		return web.Fail(err)
	}
	// The admin keeps every permission and cannot lock themselves out.
	if user.IsAdmin && !form.Active {
		return web.Invalid("active", "Yönetici hesabı pasif yapılamaz.")
	}

	values := db.Values{"name": form.Name}
	diff := map[string]any{}
	if form.Name != user.Name {
		diff["name"] = audit.Change(user.Name, form.Name)
	}
	if !user.IsAdmin {
		granted := toPermissions(form.Permissions)
		values["permissions"] = db.NewJSON(granted)
		diff["permissions"] = audit.Change(user.Permissions.V, granted)
	}
	switch {
	case form.Active && user.DeactivatedAt != nil:
		values["deactivated_at"] = nil
		diff["active"] = audit.Change(false, true)
	case !form.Active && user.DeactivatedAt == nil:
		values["deactivated_at"] = date.Now(r)
		diff["active"] = audit.Change(true, false)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &user, values); err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{EntityType: audit.User, EntityID: user.ID, Action: "updated", Actor: models.ByUser, Diff: diff})
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", user.Name+" güncellendi.")

	return web.RedirectRoute("users.index")
}

func permissionNames() []string {
	var names []string
	for _, p := range models.AllPermissions() {
		names = append(names, string(p))
	}

	return names
}

// toPermissions keeps the known permissions of names, in the catalogue's order.
func toPermissions(names []string) []models.Permission {
	granted := []models.Permission{}
	for _, p := range models.AllPermissions() {
		for _, name := range names {
			if string(p) == name {
				granted = append(granted, p)
				break
			}
		}
	}

	return granted
}
