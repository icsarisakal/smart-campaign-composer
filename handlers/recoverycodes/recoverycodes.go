// Package recoverycodes replaces the signed-in user's two-factor recovery codes, for
// when they used or lost them. The new codes are shown once.
package recoverycodes

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

type Regenerate struct {
	Password string `json:"password"`
}

func (f *Regenerate) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func Store(r *web.Request) *web.Response {
	if _, err := r.Validate[Regenerate](); err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	if !user.TwoFactorEnabled() {
		return web.RedirectRoute("account.edit")
	}
	codes := access.RecoveryCodes()
	if err := model.Update(r, user, db.Values{"two_factor_recovery_codes": codes}); err != nil {
		return web.Fail(err)
	}
	r.Session().Flash("recovery_codes", codes)
	inertia.Flash(r, "toast", "Yeni kurtarma kodları oluşturuldu; eskileri artık geçersiz.")

	return web.RedirectRoute("account.edit")
}
