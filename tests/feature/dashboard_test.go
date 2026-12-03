package feature_test

import (
	"testing"
	"time"

	"app/models"
	"app/tests"
)

func TestTheDashboardSumsTheCampaignsSentInThePeriod(t *testing.T) {
	client := tests.SignedIn(t)
	c, _ := sentRun(t, client)
	m := messagesOf(t, client, c.ID)[0]
	report(t, client, m, map[string]any{"amount": 99.9}, models.EventDelivered, models.EventClicked, models.EventConverted)

	client.Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard/Index").
		AssertProp("dashboard.days", 30).
		AssertProp("dashboard.campaigns", 1).
		AssertProp("dashboard.total.sent", 1).
		AssertProp("dashboard.total.converted", 1).
		AssertProp("dashboard.total.revenue", 99.9).
		AssertProp("dashboard.channels.0.channel", "sms").
		AssertProp("dashboard.recent.0.id", c.ID).
		AssertProp("dashboard.recent.0.total.clicked", 1).
		AssertProp("dashboard.daily.29.sent", 1).
		AssertProp("dashboard.daily.29.converted", 1)
}

func TestTheDashboardLeavesOutCampaignsBeforeThePeriod(t *testing.T) {
	client := tests.SignedIn(t)
	sentRun(t, client)
	client.Travel(10 * 24 * time.Hour)

	client.Get("/dashboard?days=7").AssertOK().AssertProp("dashboard.days", 7).AssertProp("dashboard.campaigns", 0)
	client.Get("/dashboard?days=5").AssertOK().AssertProp("dashboard.days", 30).AssertProp("dashboard.campaigns", 1)
}
