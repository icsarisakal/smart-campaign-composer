// Package twofactorchallenges finishes a sign-in that passed the password: the user
// enters the code from their authenticator app, or one of their recovery codes.
package twofactorchallenges

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/sessions"
	"app/models"
	"app/totp"
)

func Create(r *web.Request) *web.Response {
	if _, ok := pending(r); !ok {
		return web.RedirectRoute("login")
	}

	return inertia.Render("Auth/TwoFactorChallenge", nil)
}

type Challenge struct {
	Code         string `json:"code"`
	RecoveryCode string `json:"recovery_code"`
}

func (f *Challenge) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Max(10)),
		rule.Field(&f.RecoveryCode, rule.Max(20)),
	)
}

var errWrongCode = errors.New("wrong code")

func Store(r *web.Request) *web.Response {
	userID, ok := pending(r)
	if !ok {
		return web.RedirectRoute("login")
	}
	form, err := r.Validate[Challenge]()
	if err != nil {
		return web.Fail(err)
	}
	field := "code"
	if form.Code == "" {
		field = "recovery_code"
	}
	if form.Code == "" && form.RecoveryCode == "" {
		return web.Invalid("code", "Doğrulama kodunu girin.")
	}

	limit := rate.PerMinute(5)
	key := "two-factor:" + strconv.FormatInt(userID, 10)
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On(field, "Çok fazla deneme yapıldı. :seconds saniye sonra tekrar deneyin."))
		}
		return web.Fail(err)
	}

	var user models.User
	// The row lock makes the used-step check and the recovery code removal safe when the
	// same code is sent twice at once.
	err = db.Transaction(r, func(ctx context.Context) error {
		user, err = model.Query[models.User]().WhereNull("deactivated_at").LockForUpdate().Find(ctx, userID)
		if err != nil {
			return err
		}
		if !user.TwoFactorEnabled() {
			return errWrongCode
		}
		if form.Code != "" {
			return useCode(ctx, &user, form.Code)
		}

		return useRecoveryCode(ctx, &user, form.RecoveryCode)
	})
	if errors.Is(err, errWrongCode) {
		if err := rate.Hit(r, key, limit); err != nil {
			return web.Fail(err)
		}
		slog.InfoContext(r, "Two-factor challenge failed.", "user_id", userID, "with", field)
		return web.Invalid(field, "Kod geçersiz ya da daha önce kullanıldı.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}

	remember, _ := r.Session().Value[bool](sessions.PendingRemember)

	return sessions.Complete(r, &user, remember)
}

func useCode(ctx context.Context, user *models.User, code string) error {
	last := int64(0)
	if user.TwoFactorLastStep != nil {
		last = *user.TwoFactorLastStep
	}
	step, ok := totp.Verify(user.TwoFactorSecret.Value, code, date.Now(ctx), last)
	if !ok {
		return errWrongCode
	}

	return model.Update(ctx, user, db.Values{"two_factor_last_step": step})
}

func useRecoveryCode(ctx context.Context, user *models.User, code string) error {
	if user.TwoFactorRecovery == nil {
		return errWrongCode
	}
	codes := user.TwoFactorRecovery.Value
	i := slices.Index(codes, strings.ToLower(strings.TrimSpace(code)))
	if i < 0 {
		return errWrongCode
	}
	remaining := slices.Delete(slices.Clone(codes), i, i+1)
	slog.WarnContext(ctx, "Signed in with a recovery code.", "user_id", user.ID, "remaining", len(remaining))

	return model.Update(ctx, user, db.Values{"two_factor_recovery_codes": remaining})
}

// pending is the user who passed the password in this session in the last few minutes.
func pending(r *web.Request) (int64, bool) {
	id, ok := r.Session().Value[int64](sessions.PendingUser)
	if !ok {
		return 0, false
	}
	at, _ := r.Session().Value[int64](sessions.PendingAt)
	if date.Now(r).Sub(time.Unix(at, 0)) > sessions.PendingTTL {
		r.Session().Forget(sessions.PendingUser, sessions.PendingRemember, sessions.PendingAt)
		return 0, false
	}

	return id, true
}
