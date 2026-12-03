package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestTheAdminAddsAUserWhoGetsATemporaryPasswordByEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User, factories.Admin)

	client.ActingAs(&admin).PostJSON("/users", map[string]any{
		"name": "Pazarlamacı", "email": "Marketer@Example.com",
		"permissions": []string{"campaigns.view", "campaigns.create"},
	}).AssertRedirect("/users")

	user, err := model.Query[models.User]().WhereEq("email", "marketer@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !user.MustChangePassword || user.PasswordExpiresAt == nil || user.IsAdmin {
		t.Errorf("new user must_change_password %v, expires %v, admin %v", user.MustChangePassword, user.PasswordExpiresAt, user.IsAdmin)
	}
	if got := fmt.Sprint(user.Permissions.V); got != "[campaigns.view campaigns.create]" {
		t.Errorf("permissions = %s", got)
	}

	emails.AssertSent(func(m mails.TemporaryPassword, email *mail.Email) bool {
		return email.HasTo("marketer@example.com") && len(m.Password) == 16 &&
			hash.Check(m.Password, user.Password) && strings.Contains(email.Text, m.Password)
	})
	client.AssertDatabaseHas("audit_logs", db.Values{"entity_type": "user", "entity_id": user.ID, "action": "created", "user_id": admin.ID})

	// The temporary password signs in and leads straight to choosing a new one.
	sent := emails.Sent[mails.TemporaryPassword]()[0]
	browser := client.NewBrowser()
	browser.Post("/login", url.Values{"email": {"marketer@example.com"}, "password": {sent.Mailable.Password}}).
		AssertRedirect("/account")
}

func TestAUserCannotBeAddedTwiceOrWithUnknownPermissions(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User, factories.Admin)
	as := client.ActingAs(&admin)

	as.PostJSON("/users", map[string]any{"name": "Biri", "email": admin.Email}).AssertUnprocessable()
	as.PostJSON("/users", map[string]any{"name": "Biri", "email": "biri@example.com", "permissions": []string{"users.manage"}}).
		AssertUnprocessable()

	client.AssertDatabaseCount("users", 1)
	emails.AssertNothingSent()
}

func TestTheAdminChangesPermissionsAndDeactivatesAUser(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, factories.Admin)
	user := tests.UserWith(client, models.ViewCampaigns)

	// The user signs in on their own browser.
	browser := client.NewBrowser()
	browser.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/campaigns")

	client.ActingAs(&admin).PutJSON(fmt.Sprintf("/users/%d", user.ID), map[string]any{
		"name": user.Name, "permissions": []string{"campaigns.view", "audit.view"}, "active": true,
	}).AssertRedirect("/users")
	browser.Get("/audit").AssertOK()

	client.ActingAs(&admin).PutJSON(fmt.Sprintf("/users/%d", user.ID), map[string]any{
		"name": user.Name, "permissions": []string{"campaigns.view"}, "active": false,
	}).AssertRedirect("/users")

	// A deactivated user's open session ends on the next request.
	browser.Get("/campaigns").AssertRedirect("/login")
	client.AssertDatabaseHas("audit_logs", db.Values{"entity_type": "user", "entity_id": user.ID, "action": "updated"})
}

func TestTheAdminCannotBeDeactivated(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, factories.Admin)

	client.ActingAs(&admin).PutJSON(fmt.Sprintf("/users/%d", admin.ID), map[string]any{"name": admin.Name, "active": false}).
		AssertUnprocessable()
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "deactivated_at": nil})
}

func TestResettingAPasswordSendsANewOneAndSignsTheUserOut(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User, factories.Admin)
	user := tests.UserWith(client, models.ViewCampaigns)

	browser := client.NewBrowser()
	browser.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/campaigns")

	client.ActingAs(&admin).Post(fmt.Sprintf("/users/%d/password-reset", user.ID), nil).
		AssertRedirect(fmt.Sprintf("/users/%d/edit", user.ID))

	emails.AssertSent(func(m mails.TemporaryPassword, email *mail.Email) bool {
		return m.Reset && email.HasTo(user.Email)
	})
	browser.Get("/campaigns").AssertRedirect("/login")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "must_change_password": true})
}

func TestAFailedEmailKeepsTheUserAndTellsTheAdmin(t *testing.T) {
	// Nothing listens on port 1, so the SMTP transport fails to connect.
	client := tests.New(t, laraveltest.Env(map[string]string{"MAIL_MAILER": "smtp", "SMTP_HOST": "127.0.0.1", "SMTP_PORT": "1"}))
	admin := client.Create(factories.User, factories.Admin)

	client.ActingAs(&admin).PostJSON("/users", map[string]any{"name": "Biri", "email": "biri@example.com"}).
		AssertRedirect("/users").
		AssertFlash("error", "biri@example.com adresine e-posta gönderilemedi. Şifreyi sıfırlayarak yeniden deneyin.")
	client.AssertDatabaseHas("users", db.Values{"email": "biri@example.com"})
}
