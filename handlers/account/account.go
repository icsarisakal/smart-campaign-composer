// Package account is the signed-in user's own page: their password and two-factor
// authentication. A user with a temporary password is held here until they change it.
package account

import (
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/models"
	"app/totp"
)

func Edit(r *web.Request) *web.Response {
	user := r.User[models.User]()

	twoFactor := map[string]any{"enabled": user.TwoFactorEnabled(), "pending": nil}
	if user.TwoFactorSecret != nil && !user.TwoFactorEnabled() {
		// Setup in progress: the user scans the code, then confirms it with a code.
		uri := totp.URI(config.From(r).App.Name, user.Email, user.TwoFactorSecret.Value)
		qr, err := access.QRCode(uri)
		if err != nil {
			return web.Fail(err)
		}
		twoFactor["pending"] = map[string]string{"secret": user.TwoFactorSecret.Value, "qr": qr}
	}
	if user.TwoFactorRecovery != nil {
		twoFactor["recovery_codes_left"] = len(user.TwoFactorRecovery.Value)
	}

	// Recovery codes are shown once, right after they are made.
	codes, _ := r.Session().Pull[[]string]("recovery_codes")

	return inertia.Render("Account/Edit", inertia.Props{
		"mustChangePassword": user.MustChangePassword,
		"twoFactor":          twoFactor,
		"recoveryCodes":      codes,
	})
}
