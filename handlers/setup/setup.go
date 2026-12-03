// Package setup creates the first user, the admin, on a fresh install. It closes for
// good once any user exists; the admin adds everyone else from the users page.
package setup

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/models"
)

var errDone = errors.New("setup is already done")

func Create(r *web.Request) *web.Response {
	done, err := model.Query[models.User]().Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if done {
		return web.RedirectRoute("login")
	}

	return inertia.Render("Auth/Setup", nil)
}

type Admin struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Admin) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Password.Min(10).Letters().Numbers(), hash.Password, rule.Confirmed),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Admin]()
	if err != nil {
		return web.Fail(err)
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Name: form.Name, Email: form.Email, Password: hashed, IsAdmin: true,
		Permissions: db.NewJSON(models.AllPermissions()),
	}
	// The check and the insert share a transaction, and the users_single_admin index
	// rejects a second admin, so two setups sent at once cannot both succeed.
	err = db.Transaction(r, func(ctx context.Context) error {
		done, err := model.Query[models.User]().Exists(ctx)
		if err != nil {
			return err
		}
		if done {
			return errDone
		}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{
			EntityType: audit.User, EntityID: user.ID, Action: "created", Actor: models.BySystem,
			Diff: map[string]any{"email": user.Email, "admin": true, "via": "setup"},
		})
	})
	if errors.Is(err, errDone) || db.IsUniqueViolation(err) {
		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Yönetici hesabı oluşturuldu. Kullanıcıları Kullanıcılar sayfasından ekleyebilirsiniz.")

	return web.Redirect(access.Home(&user))
}
