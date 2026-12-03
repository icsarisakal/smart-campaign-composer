// Package twofactorconfirmations finishes turning on two-factor authentication: a code
// from the authenticator app proves the user scanned the secret, and the user gets
// their recovery codes, shown once.
package twofactorconfirmations

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/models"
	"app/totp"
)

type Confirm struct {
	Code string `json:"code"`
}

func (f *Confirm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(10)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Confirm]()
	if err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	if user.TwoFactorSecret == nil || user.TwoFactorEnabled() {
		return web.RedirectRoute("account.edit")
	}
	step, ok := totp.Verify(user.TwoFactorSecret.Value, form.Code, date.Now(r), 0)
	if !ok {
		return web.Invalid("code", "Kod doğrulanamadı. Uygulamadaki güncel kodu girin.")
	}

	codes := access.RecoveryCodes()
	err = db.Transaction(r, func(ctx context.Context) error {
		err := model.Update(ctx, user, db.Values{
			"two_factor_confirmed_at": date.Now(ctx), "two_factor_last_step": step, "two_factor_recovery_codes": codes,
		})
		if err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{EntityType: audit.User, EntityID: user.ID, Action: "two_factor.enabled", Actor: models.ByUser})
	})
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Flash("recovery_codes", codes)
	inertia.Flash(r, "toast", "İki adımlı doğrulama açıldı. Kurtarma kodlarınızı saklayın.")

	return web.RedirectRoute("account.edit")
}
