package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheHomePageOpensTheDashboard(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/dashboard")
}
