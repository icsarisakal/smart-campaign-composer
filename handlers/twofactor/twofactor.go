// Package twofactor turns two-factor authentication on and off for the signed-in user.
// Turning it on stores a new secret; it takes effect once twofactorconfirmations
// accepts a code from the authenticator app.
package twofactor

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/totp"
)

func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.TwoFactorEnabled() {
		return web.RedirectRoute("account.edit")
	}
	secret, err := totp.NewSecret()
	if err != nil {
		return web.Fail(err)
	}
	err = model.Update(r, user, db.Values{
		"two_factor_secret": secret, "two_factor_confirmed_at": nil,
		"two_factor_recovery_codes": nil, "two_factor_last_step": nil,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("account.edit")
}

type Disable struct {
	Password string `json:"password"`
}

func (f *Disable) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func Destroy(r *web.Request) *web.Response {
	if _, err := r.Validate[Disable](); err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	err := db.Transaction(r, func(ctx context.Context) error {
		if err := Clear(ctx, user); err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{EntityType: audit.User, EntityID: user.ID, Action: "two_factor.disabled", Actor: models.ByUser})
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "İki adımlı doğrulama kapatıldı.")

	return web.RedirectRoute("account.edit")
}

// Clear removes a user's two-factor secret and recovery codes.
func Clear(ctx context.Context, user *models.User) error {
	return model.Update(ctx, user, db.Values{
		"two_factor_secret": nil, "two_factor_confirmed_at": nil,
		"two_factor_recovery_codes": nil, "two_factor_last_step": nil,
	})
}
