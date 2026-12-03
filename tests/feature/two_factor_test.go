package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/totp"
)

func itoa(id int64) string { return strconv.FormatInt(id, 10) }

func reload(t *testing.T, client *laraveltest.Client, id int64) models.User {
	t.Helper()
	user, err := model.Find[models.User](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return user
}

func codeAt(t *testing.T, secret string, at time.Time) string {
	t.Helper()
	code, err := totp.Code(secret, totp.Step(at))
	if err != nil {
		t.Fatal(err)
	}

	return code
}

func TestAUserTurnsOnTwoFactorAuthentication(t *testing.T) {
	client := tests.New(t)
	user := tests.UserWith(client, models.ViewCampaigns)

	client.ActingAs(&user).Post("/account/two-factor", nil).AssertRedirect("/account")
	user = reload(t, client, user.ID)
	if user.TwoFactorSecret == nil || user.TwoFactorEnabled() {
		t.Fatal("turning on should store a secret that is not confirmed yet")
	}
	client.ActingAs(&user).Get("/account").
		AssertProp("twoFactor.enabled", false).
		AssertProp("twoFactor.pending.secret", user.TwoFactorSecret.Value)

	client.ActingAs(&user).Post("/account/two-factor/confirmation", url.Values{"code": {"000000"}}).AssertInvalid("code")

	code := codeAt(t, user.TwoFactorSecret.Value, date.Now(client.Context()))
	client.ActingAs(&user).Post("/account/two-factor/confirmation", url.Values{"code": {code}}).
		AssertRedirect("/account").
		AssertSessionPresent("recovery_codes")

	user = reload(t, client, user.ID)
	if !user.TwoFactorEnabled() || len(user.TwoFactorRecovery.Value) != 8 {
		t.Errorf("enabled %v with %d recovery codes, want enabled with 8", user.TwoFactorEnabled(), len(user.TwoFactorRecovery.Value))
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"entity_type": "user", "entity_id": user.ID, "action": "two_factor.enabled"})
}

// twoFactorUser has two-factor authentication turned on with secret and two recovery codes.
func twoFactorUser(client *laraveltest.Client, secret string) models.User {
	return client.Create(factories.User, func(u *models.User) {
		u.Permissions = db.NewJSON([]models.Permission{models.ViewCampaigns})
		u.TwoFactorSecret = new(crypt.NewEncrypted(secret))
		u.TwoFactorRecovery = new(crypt.NewEncrypted([]string{"abcde-fghjk", "mnpqr-stuvw"}))
		u.TwoFactorConfirmed = new(time.Now())
	})
}

func TestSigningInWithTwoFactorNeedsTheCodeAndRefusesAReplay(t *testing.T) {
	client := tests.New(t)
	secret, _ := totp.NewSecret()
	user := twoFactorUser(client, secret)
	credentials := url.Values{"email": {user.Email}, "password": {"password"}}

	client.Post("/login", credentials).AssertRedirect("/two-factor-challenge").AssertGuest()
	client.Get("/campaigns").AssertRedirect("/login")

	client.Post("/two-factor-challenge", url.Values{"code": {"123456"}}).AssertInvalid("code").AssertGuest()

	code := codeAt(t, secret, date.Now(client.Context()))
	client.Post("/two-factor-challenge", url.Values{"code": {code}}).
		AssertRedirect("/campaigns").
		AssertAuthenticatedAs(&user)

	// The same code cannot finish a second sign-in.
	other := client.NewBrowser()
	other.Post("/login", credentials).AssertRedirect("/two-factor-challenge")
	other.Post("/two-factor-challenge", url.Values{"code": {code}}).AssertInvalid("code").AssertGuest()
}

func TestARecoveryCodeSignsInOnce(t *testing.T) {
	client := tests.New(t)
	secret, _ := totp.NewSecret()
	user := twoFactorUser(client, secret)
	credentials := url.Values{"email": {user.Email}, "password": {"password"}}

	client.Post("/login", credentials).AssertRedirect("/two-factor-challenge")
	client.Post("/two-factor-challenge", url.Values{"recovery_code": {"ABCDE-FGHJK"}}).AssertAuthenticatedAs(&user)

	other := client.NewBrowser()
	other.Post("/login", credentials)
	other.Post("/two-factor-challenge", url.Values{"recovery_code": {"abcde-fghjk"}}).AssertInvalid("recovery_code").AssertGuest()

	if left := reload(t, client, user.ID).TwoFactorRecovery.Value; len(left) != 1 || left[0] != "mnpqr-stuvw" {
		t.Errorf("recovery codes left %v, want only the unused one", left)
	}
}

func TestTheTwoFactorStepExpires(t *testing.T) {
	client := tests.New(t)
	secret, _ := totp.NewSecret()
	user := twoFactorUser(client, secret)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/two-factor-challenge")
	client.Travel(6 * time.Minute)
	code := codeAt(t, secret, date.Now(client.Context()))
	client.Post("/two-factor-challenge", url.Values{"code": {code}}).AssertRedirect("/login").AssertGuest()
}

func TestTwoFactorIsTurnedOffWithThePasswordOrByTheAdmin(t *testing.T) {
	client := tests.New(t)
	secret, _ := totp.NewSecret()
	user := twoFactorUser(client, secret)
	admin := client.Create(factories.User, factories.Admin)

	client.ActingAs(&user).DeleteJSON("/account/two-factor", map[string]string{"password": "wrong"}).AssertUnprocessable()
	client.ActingAs(&user).DeleteJSON("/account/two-factor", map[string]string{"password": "password"}).AssertRedirect("/account")
	if reload(t, client, user.ID).TwoFactorEnabled() {
		t.Fatal("two-factor still on after the user turned it off")
	}

	other := twoFactorUser(client, secret)
	client.ActingAs(&admin).Delete("/users/" + itoa(other.ID) + "/two-factor").AssertRedirect("/users/" + itoa(other.ID) + "/edit")
	if reload(t, client, other.ID).TwoFactorEnabled() {
		t.Fatal("two-factor still on after the admin reset it")
	}
}
