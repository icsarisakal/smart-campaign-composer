package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCustomerSegmentViewFlattensConsentsAndLastMessages(t *testing.T) {
	client := tests.SignedIn(t)
	now := client.Now().UTC()

	customer := client.Create(factories.Customer, func(c *models.Customer) {
		c.BirthDate = new(date.Of(now.AddDate(-30, 0, -1)))
	})
	client.Create(factories.CustomerConsent.For("customer", customer).State(factories.ConsentFor(models.SMS, models.OptIn)))
	client.Create(factories.CustomerConsent.For("customer", customer).State(factories.ConsentFor(models.Email, models.OptOut)))
	message := client.Create(factories.Message.For("customer", customer))
	withoutConsent := client.Create(factories.Customer)

	row, err := model.Find[models.CustomerSegment](client.Context(), customer.ID)
	if err != nil {
		t.Fatal(err)
	}

	if row.Age == nil || *row.Age != 30 {
		t.Errorf("age = %v, want 30", row.Age)
	}
	if !row.SMSOptIn || row.EmailOptIn {
		t.Errorf("sms_opt_in = %v, email_opt_in = %v, want true and false", row.SMSOptIn, row.EmailOptIn)
	}
	assertTime(t, "last_sms_at", row.LastSMSAt, *message.SentAt)
	if row.LastEmailAt != nil {
		t.Errorf("last_email_at = %s, want nil", row.LastEmailAt)
	}
	if row.TotalOrders != 0 || !row.TotalSpent.IsZero() || row.DaysSinceLastOrder != nil {
		t.Errorf("customer without metrics got orders %d, spent %s, days %v", row.TotalOrders, row.TotalSpent, row.DaysSinceLastOrder)
	}

	other, err := model.Find[models.CustomerSegment](client.Context(), withoutConsent.ID)
	if err != nil {
		t.Fatal(err)
	}
	if other.SMSOptIn || other.EmailOptIn {
		t.Errorf("customer without consent rows is opted in: sms %v, email %v", other.SMSOptIn, other.EmailOptIn)
	}
}

func TestCustomerSegmentViewCountsDaysSinceLastOrder(t *testing.T) {
	client := tests.SignedIn(t)
	now := client.Now().UTC()
	customer := client.Create(factories.Customer)
	client.Create(factories.CustomerEvent.For("customer", customer).State(factories.PurchaseOf(250, now.AddDate(0, 0, -10))))
	refreshMetrics(t, client)

	row, err := model.Find[models.CustomerSegment](client.Context(), customer.ID)
	if err != nil {
		t.Fatal(err)
	}

	if row.DaysSinceLastOrder == nil || *row.DaysSinceLastOrder != 10 {
		t.Errorf("days_since_last_order = %v, want 10", row.DaysSinceLastOrder)
	}
	if row.TotalOrders != 1 {
		t.Errorf("total_orders = %d, want 1", row.TotalOrders)
	}
}

func TestCampaignStatsCountsMessagesAndDistinctEngagement(t *testing.T) {
	client := tests.SignedIn(t)
	campaign := client.Create(factories.Campaign)
	content := client.Create(factories.CampaignContent.For("campaign", campaign))
	messages := client.CreateMany(3, factories.Message.Recycle(campaign, content))
	client.Create(factories.Message.Recycle(campaign, content).State(factories.MessageStatusOf(models.MessageFailed)))
	client.Create(factories.Message)

	for _, m := range messages[:2] {
		client.Create(factories.MessageEvent.For("message", m))
	}
	client.CreateMany(2, factories.MessageEvent.For("message", messages[0]).State(factories.MessageEventOf(models.EventOpened)))
	client.Create(factories.MessageEvent.For("message", messages[0]).State(factories.MessageEventOf(models.EventClicked)))

	stats, err := model.Find[models.CampaignStat](client.Context(), campaign.ID)
	if err != nil {
		t.Fatal(err)
	}

	want := models.CampaignStat{ID: campaign.ID, TotalMessages: 4, Sent: 3, Failed: 1, Delivered: 2, Opened: 1, Clicked: 1}
	if stats != want {
		t.Errorf("stats = %+v, want %+v", stats, want)
	}
}

func TestCampaignStatsHasAZeroRowForACampaignWithoutMessages(t *testing.T) {
	client := tests.SignedIn(t)
	campaign := client.Create(factories.Campaign, func(c *models.Campaign) {
		c.ScheduledAt = new(client.Now().Add(time.Hour))
	})

	stats, err := model.Find[models.CampaignStat](client.Context(), campaign.ID)
	if err != nil {
		t.Fatal(err)
	}

	if (stats != models.CampaignStat{ID: campaign.ID}) {
		t.Errorf("stats = %+v, want zeros", stats)
	}
}
