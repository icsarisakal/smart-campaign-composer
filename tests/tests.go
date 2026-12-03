package tests

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/database/factories"
	"app/models"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"DELIVERY_DRIVER":      "fake",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"LLM_DRIVER":           "fake",
			"LLM_MODEL":            "claude-opus-5-5",
			"LLM_FALLBACK_MODEL":   "claude-sonnet-5-5",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WEBHOOK_SECRET":       "testing-webhook-secret",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// SignedIn is New with the admin signed in, for tests of pages and actions that are not
// about who may use them.
func SignedIn(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	client := New(t, with...)
	admin := client.Create(factories.User, factories.Admin)

	return client.ActingAs(&admin)
}

// UserWith creates a user who holds only permissions.
func UserWith(client *laraveltest.Client, permissions ...models.Permission) models.User {
	return client.Create(factories.User, func(u *models.User) {
		u.Permissions = db.NewJSON(append([]models.Permission{}, permissions...))
	})
}
