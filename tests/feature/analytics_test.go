package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/analytics"
	"app/delivery"
	"app/models"
	"app/sending"
	"app/tests"
)

// sentCampaign sends a campaign on channels to customers through the fake provider.
func sentCampaign(t *testing.T, client *laraveltest.Client, channels []models.Channel, abTest bool) (models.Campaign, []models.Message) {
	t.Helper()
	c, _ := scheduledCampaign(t, client, channels, abTest)
	startSending(t, client, c.ID)
	messages := messagesOf(t, client, c.ID)
	client.Attempt(chunkOf(c, messages)).AssertSucceeded()

	return c, messagesOf(t, client, c.ID)
}

// report records the provider's events for m.
func report(t *testing.T, client *laraveltest.Client, m models.Message, data map[string]any, events ...models.MessageEventType) {
	t.Helper()
	for _, e := range events {
		recorded, err := sending.Record(client.Context(), m.Channel, delivery.Event{
			ProviderEventID: *m.ProviderMsgID + ":" + string(e), ProviderMessageID: *m.ProviderMsgID,
			Event: e, OccurredAt: client.Now(), Data: data,
		})
		if err != nil || recorded != sending.EventRecorded {
			t.Fatalf("record %s = %v, %v", e, recorded, err)
		}
	}
}

func TestACampaignReportCountsEachChannelsFunnel(t *testing.T) {
	client := tests.SignedIn(t)
	for range 3 {
		smsCustomer(client, "Ankara", true)
	}
	c, messages := sentCampaign(t, client, []models.Channel{models.SMS, models.Email}, false)

	var sms, email []models.Message
	for _, m := range messages {
		if m.Channel == models.SMS {
			sms = append(sms, m)
		} else {
			email = append(email, m)
		}
	}
	report(t, client, sms[0], map[string]any{"amount": 120.5}, models.EventDelivered, models.EventClicked, models.EventConverted)
	report(t, client, sms[1], nil, models.EventDelivered)
	report(t, client, sms[2], map[string]any{"reason": "number not in service", "permanent": true}, models.EventFailed)
	report(t, client, email[0], nil, models.EventDelivered, models.EventOpened)
	report(t, client, email[1], nil, models.EventDelivered, models.EventOpened, models.EventUnsubscribed)

	r, err := analytics.CampaignReport(client.Context(), c.ID)
	if err != nil {
		t.Fatal(err)
	}

	if len(r.Channels) != 2 || r.Channels[0].Channel != models.SMS {
		t.Fatalf("channels = %+v", r.Channels)
	}
	s, e := r.Channels[0], r.Channels[1]
	if s.Sent != 3 || s.Delivered != 2 || s.Failed != 1 || s.Clicked != 1 || s.Converted != 1 || s.Revenue != 120.5 || s.Rates.Open != nil {
		t.Errorf("sms = %+v", s)
	}
	if s.Rates.Delivery != 2.0/3 || s.Rates.Click != 0.5 {
		t.Errorf("sms rates = %+v", s.Rates)
	}
	if e.Delivered != 2 || e.Opened != 2 || e.Unsubscribed != 1 || e.Rates.Open == nil || *e.Rates.Open != 1 {
		t.Errorf("email = %+v", e)
	}
	if r.Total.Messages != 6 || r.Total.Delivered != 4 || r.Total.Rates.Open == nil || *r.Total.Rates.Open != 1 || r.ABTest != nil {
		t.Errorf("total = %+v, ab test %+v", r.Total, r.ABTest)
	}
}

func TestACampaignReportComparesTheEmailVariants(t *testing.T) {
	client := tests.SignedIn(t)
	for range 20 {
		smsCustomer(client, "Ankara", true)
	}
	c, messages := sentCampaign(t, client, []models.Channel{models.Email}, true)
	for _, m := range messages {
		report(t, client, m, nil, models.EventDelivered)
	}

	r, err := analytics.CampaignReport(client.Context(), c.ID)
	if err != nil {
		t.Fatal(err)
	}

	if len(r.Funnels) != 2 || r.Funnels[0].Variant != models.VariantA || r.Funnels[1].Variant != models.VariantB {
		t.Fatalf("funnels = %+v", r.Funnels)
	}
	if r.ABTest == nil || r.ABTest.DeliveredA+r.ABTest.DeliveredB != 20 || r.ABTest.Enough || r.ABTest.Click.Winner != nil {
		t.Errorf("ab test = %+v", r.ABTest)
	}
}

func TestACampaignTimelineCountsEventsPerBucket(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	smsCustomer(client, "Ankara", false)
	c, messages := sentCampaign(t, client, []models.Channel{models.SMS}, false)
	started := *campaign(t, client, c.ID).SendingStartedAt
	report(t, client, messages[0], nil, models.EventDelivered)
	client.Travel(10 * time.Minute)
	report(t, client, messages[1], nil, models.EventDelivered, models.EventClicked)

	timeline, err := analytics.CampaignTimeline(client.Context(), c.ID, started)
	if err != nil {
		t.Fatal(err)
	}

	if timeline.BucketSeconds != 60 || len(timeline.Points) < 10 {
		t.Fatalf("timeline has %d points of %d s", len(timeline.Points), timeline.BucketSeconds)
	}
	var delivered, clicked int64
	for _, p := range timeline.Points {
		delivered += p.Delivered
		clicked += p.Clicked
	}
	first, last := timeline.Points[0], timeline.Points[len(timeline.Points)-1]
	if delivered != 2 || clicked != 1 || first.Delivered != 1 || last.Clicked != 1 {
		t.Errorf("timeline = %+v", timeline.Points)
	}
}
