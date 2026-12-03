// Package sessions signs users in and out. A user with two-factor authentication is not
// signed in by the password alone: the session remembers who passed the password, and
// twofactorchallenges finishes the sign-in with a code.
package sessions

import (
	"errors"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

// Session keys of a sign-in that still needs its two-factor code.
const (
	PendingUser     = "login.user_id"
	PendingRemember = "login.remember"
	PendingAt       = "login.at"
)

// PendingTTL is how long the code may be entered after the password.
const PendingTTL = 5 * time.Minute

const invalidCredentials = "E-posta ya da şifre hatalı."

func Create(r *web.Request) *web.Response {
	exists, err := model.Query[models.User]().Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		return web.RedirectRoute("setup")
	}

	return inertia.Render("Auth/Login", nil)
}

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Çok fazla deneme yapıldı. :seconds saniye sonra tekrar deneyin."))
		}
		return web.Fail(err)
	}

	// Deactivated users are not found (models.Users), so they get the same answer as a
	// wrong password and the form does not reveal which accounts exist.
	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		if err := rate.Hit(r, key, limit); err != nil {
			return web.Fail(err)
		}
		slog.InfoContext(r, "Sign-in failed.", "reason", "credentials")
		return web.Invalid("email", invalidCredentials)
	}
	if user.MustChangePassword && user.PasswordExpiresAt != nil && date.Now(r).After(*user.PasswordExpiresAt) {
		slog.InfoContext(r, "Sign-in failed.", "reason", "temporary password expired", "user_id", user.ID)
		return web.Invalid("email", "Geçici şifrenizin süresi doldu. Yöneticinizden şifrenizi sıfırlamasını isteyin.")
	}
	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}

	if user.TwoFactorEnabled() {
		r.Session().Regenerate()
		r.Session().Put(PendingUser, user.ID)
		r.Session().Put(PendingRemember, form.Remember)
		r.Session().Put(PendingAt, date.Now(r).Unix())

		return web.RedirectRoute("two-factor.challenge")
	}

	return Complete(r, user, form.Remember)
}

// Complete signs user in once every factor passed and sends them where they wanted to go.
func Complete(r *web.Request, user *models.User, remember bool) *web.Response {
	r.Session().Forget(PendingUser, PendingRemember, PendingAt)
	if err := auth.Login(r, user, remember); err != nil {
		return web.Fail(err)
	}
	if _, err := model.Query[models.User]().WhereEq("id", user.ID).
		Update(r, db.Values{"last_login_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "Signed in.", "user_id", user.ID, "two_factor", user.TwoFactorEnabled())

	if user.MustChangePassword {
		return web.RedirectRoute("account.edit")
	}

	return auth.RedirectIntended(access.Home(user))
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
