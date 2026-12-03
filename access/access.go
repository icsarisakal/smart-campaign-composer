// Package access holds what sign-in and permissions share: the middleware that guards
// routes, temporary passwords, two-factor recovery codes, and where a user lands.
package access

import (
	"crypto/rand"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// TemporaryPasswordTTL is how long a password the admin issued may be used to sign in.
const TemporaryPasswordTTL = 72 * time.Hour

// Requires lets through only users who hold Permission. Pages check it on the
// server; the frontend hides what a user cannot do, but that protects nothing.
type Requires struct {
	Permission models.Permission
}

func (m Requires) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.Allowed(m.Permission)); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// Admin lets through only the admin.
type Admin struct{}

func (Admin) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// PasswordChanged sends a user who signed in with a temporary password to the
// account page until they choose their own.
type PasswordChanged struct{}

func (PasswordChanged) Handle(r *web.Request, next web.Next) *web.Response {
	if user := r.User[models.User](); user != nil && user.MustChangePassword {
		return web.RedirectRoute("account.edit")
	}

	return next(r)
}

// Home is the first page a user may open: the dashboard, else the first part they
// hold, else their account page.
func Home(user *models.User) string {
	pages := []struct {
		permission models.Permission
		path       string
	}{
		{models.ViewDashboard, "/dashboard"},
		{models.ViewCampaigns, "/campaigns"},
		{models.UseSegmentLab, "/segments/lab"},
		{models.ManageThemes, "/themes"},
		{models.ManageBrand, "/settings/brand"},
		{models.ManageAI, "/settings/ai"},
		{models.ViewAudit, "/audit"},
	}
	for _, page := range pages {
		if user.Has(page.permission) {
			return page.path
		}
	}
	if user.IsAdmin {
		return "/users"
	}

	return "/account"
}

// unambiguous leaves out characters that are easy to misread: 0/O, 1/l/I.
const unambiguous = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// TemporaryPassword is a random 16-character password, about 93 bits.
func TemporaryPassword() string {
	return random(16, unambiguous)
}

// RecoveryCodes are eight single-use codes for signing in without the authenticator.
func RecoveryCodes() []string {
	codes := make([]string, 8)
	for i := range codes {
		code := random(10, "abcdefghjkmnpqrstuvwxyz23456789")
		codes[i] = code[:5] + "-" + code[5:]
	}

	return codes
}

// random draws n characters of alphabet from crypto/rand. Rejection sampling keeps
// every character equally likely.
func random(n int, alphabet string) string {
	out := make([]byte, 0, n)
	limit := 256 - 256%len(alphabet)
	buf := make([]byte, 1)
	for len(out) < n {
		_, _ = rand.Read(buf) // crypto/rand.Read never fails on supported platforms.
		if int(buf[0]) >= limit {
			continue
		}
		out = append(out, alphabet[int(buf[0])%len(alphabet)])
	}

	return string(out)
}
