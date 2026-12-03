package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAFreshInstallSendsTheFirstVisitorToSetup(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
	client.Get("/login").AssertRedirect("/setup")
	client.Get("/setup").AssertOK().AssertInertia("Auth/Setup")
}

func TestSetupCreatesTheAdminOnlyOnce(t *testing.T) {
	client := tests.New(t)
	form := url.Values{
		"name": {"Yönetici"}, "email": {"Admin@Example.com"},
		"password": {"guclu-sifre-42"}, "password_confirmation": {"guclu-sifre-42"},
	}

	client.Post("/setup", form).AssertRedirect("/dashboard").AssertAuthenticated()
	client.AssertDatabaseHas("users", db.Values{"email": "admin@example.com", "is_admin": true})

	second := client.NewBrowser()
	form.Set("email", "other@example.com")
	second.Post("/setup", form).AssertRedirect("/login").AssertGuest()
	second.Get("/setup").AssertRedirect("/login")
	client.AssertDatabaseCount("users", 1)
}

func TestSetupRejectsAWeakPassword(t *testing.T) {
	client := tests.New(t)

	client.Post("/setup", url.Values{
		"name": {"Yönetici"}, "email": {"admin@example.com"}, "password": {"short"}, "password_confirmation": {"short"},
	}).AssertInvalid("password")
	client.AssertDatabaseCount("users", 0)
}

func TestAUserSignsInAndOut(t *testing.T) {
	client := tests.New(t)
	user := tests.UserWith(client, models.ViewCampaigns)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/campaigns").
		AssertAuthenticatedAs(&user)
	client.Get("/campaigns").AssertOK()

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
	client.Get("/campaigns").AssertRedirect("/login")
}

func TestWrongPasswordsAreRejectedAndThrottled(t *testing.T) {
	client := tests.New(t)
	user := tests.UserWith(client, models.ViewCampaigns)
	wrong := url.Values{"email": {user.Email}, "password": {"not-the-password"}}

	for range 5 {
		client.Post("/login", wrong).AssertInvalidMessage("email", "E-posta ya da şifre hatalı.").AssertGuest()
	}
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestADeactivatedUserCannotSignIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.DeactivatedAt = new(time.Now()) })

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "E-posta ya da şifre hatalı.").
		AssertGuest()
}

func TestAnExpiredTemporaryPasswordCannotSignIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) {
		u.MustChangePassword = true
		u.PasswordExpiresAt = new(time.Now().Add(-time.Hour))
	})

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestATemporaryPasswordMustBeChangedBeforeAnythingElse(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) {
		u.MustChangePassword = true
		u.PasswordExpiresAt = new(time.Now().Add(time.Hour))
		u.Permissions = db.NewJSON([]models.Permission{models.ViewCampaigns})
	})

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/account")
	client.Get("/campaigns").AssertRedirect("/account")
	client.Get("/account").AssertOK().AssertProp("mustChangePassword", true)

	client.Put("/account/password", url.Values{
		"current_password": {"password"}, "password": {"password"}, "password_confirmation": {"password"},
	}).AssertInvalid("password")

	client.Put("/account/password", url.Values{
		"current_password": {"password"}, "password": {"yeni-sifre-2026"}, "password_confirmation": {"yeni-sifre-2026"},
	}).AssertRedirect("/campaigns")

	client.Get("/campaigns").AssertOK()
	changed, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if changed.MustChangePassword || changed.PasswordExpiresAt != nil {
		t.Errorf("must_change_password %v, expires %v; want both cleared", changed.MustChangePassword, changed.PasswordExpiresAt)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"entity_type": "user", "entity_id": user.ID, "action": "password.changed", "user_id": user.ID})
}

func TestTheSignInTimeIsRecorded(t *testing.T) {
	client := tests.New(t)
	user := tests.UserWith(client, models.ViewDashboard)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/dashboard")

	signedIn, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if signedIn.LastLoginAt == nil || date.Now(client.Context()).Sub(*signedIn.LastLoginAt) > time.Minute {
		t.Errorf("last_login_at = %v, want now", signedIn.LastLoginAt)
	}
}
