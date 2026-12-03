// Package accountpasswords changes the signed-in user's password. It is also how a
// user replaces the temporary password the admin sent them.
package accountpasswords

import (
	"context"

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

type UpdatePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (UpdatePassword) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *UpdatePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Password.Min(10).Letters().Numbers(), hash.Password, rule.Confirmed),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePassword]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Password == form.CurrentPassword {
		return web.Invalid("password", "Yeni şifre mevcut şifreyle aynı olamaz.")
	}

	user := r.User[models.User]()
	wasTemporary := user.MustChangePassword
	// UpdatePassword stores the new hash and signs out the user's other sessions.
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, user, db.Values{"must_change_password": false, "password_expires_at": nil}); err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{
			EntityType: audit.User, EntityID: user.ID, Action: "password.changed", Actor: models.ByUser,
			Diff: map[string]any{"was_temporary": wasTemporary},
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Şifreniz değiştirildi.")
	if wasTemporary {
		return web.Redirect(access.Home(user))
	}

	return web.RedirectRoute("account.edit")
}
