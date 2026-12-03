package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheHomePageOpensTheCampaigns(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/campaigns")
}
