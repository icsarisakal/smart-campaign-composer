package feature_test

import (
	"crypto/md5"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/workflowtest"

	"app/campaigns"
	"app/database/factories"
	"app/models"
	"app/sending"
	"app/tests"
	"app/workflows"
)

// scheduledCampaign runs a campaign on channels through review and schedules it an
// hour from now. Create the customers it should reach first.
func scheduledCampaign(t *testing.T, client *laraveltest.Client, channels []models.Channel, abTest bool) (models.Campaign, *workflowtest.Run) {
	t.Helper()
	fake := fakeLLM(client)
	plan := readyPlanResult(channels, abTest)
	fake.ReplyFor("plan", plan)
	scriptParts(fake, channels)
	c := newCampaign(t, client)

	run := workflowtest.Start(client, workflows.CampaignLifecycle{CampaignID: c.ID})
	run.AssertWaitingFor(workflows.CommandsFor(c.ID))
	approveParts(t, client, c.ID, append([]campaigns.Part{campaigns.PartPlan, campaigns.PartSegment}, campaigns.ContentParts(*plan.Plan)...)...)
	run.Resume(workflows.CommandsFor(c.ID), workflows.Command{Action: workflows.Approve, ScheduledAt: client.Now().Add(time.Hour)})
	if got := campaign(t, client, c.ID); got.Status != models.Scheduled {
		t.Fatalf("campaign is %s, want scheduled (%v)", got.Status, got.LastError)
	}

	return campaign(t, client, c.ID), run
}

func startSending(t *testing.T, client *laraveltest.Client, id int64) sending.Started {
	t.Helper()
	started, err := sending.Start(client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return started
}

func messagesOf(t *testing.T, client *laraveltest.Client, campaignID int64) []models.Message {
	t.Helper()
	messages, err := model.Query[models.Message]().WhereEq("campaign_id", campaignID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return messages
}

func TestStartingToSendWritesAMessagePerReachableCustomerAndChannel(t *testing.T) {
	client := tests.New(t)
	smsOnly := smsCustomer(client, "Ankara", false)
	both := smsCustomer(client, "Ankara", true)
	client.Create(factories.Customer, func(c *models.Customer) { c.City = new("Ankara") })
	suppressed := smsCustomer(client, "Ankara", false)
	suppress(t, client, models.SMS, *suppressed.Phone)
	capped := smsCustomer(client, "Ankara", false)
	client.Create(factories.Message.For("customer", capped), func(m *models.Message) { m.SentAt = new(client.Now().AddDate(0, 0, -2)) })
	smsCustomer(client, "İzmir", true)
	c, _ := scheduledCampaign(t, client, []models.Channel{models.SMS, models.Email}, false)

	started := startSending(t, client, c.ID)

	if !started.Proceed || started.Messages != 3 {
		t.Fatalf("started = %+v, want 3 messages", started)
	}
	got := map[string]bool{}
	for _, m := range messagesOf(t, client, c.ID) {
		got[fmt.Sprintf("%d:%s", m.CustomerID, m.Channel)] = true
		if m.Status != models.MessageQueued || m.IdempotencyKey != fmt.Sprintf("%d:%d:%s:A", c.ID, m.CustomerID, m.Channel) {
			t.Errorf("message %d is %s with key %q", m.ID, m.Status, m.IdempotencyKey)
		}
	}
	for _, want := range []string{fmt.Sprintf("%d:sms", smsOnly.ID), fmt.Sprintf("%d:sms", both.ID), fmt.Sprintf("%d:email", both.ID)} {
		if !got[want] {
			t.Errorf("no message for %s; got %v", want, got)
		}
	}
	if after := campaign(t, client, c.ID); after.Stage != models.StageSending || after.SendingStartedAt == nil {
		t.Errorf("campaign = stage %s, sending started %v", after.Stage, after.SendingStartedAt)
	}

	if again := startSending(t, client, c.ID); again.Messages != 3 {
		t.Errorf("starting again left %d messages, want 3", again.Messages)
	}
}

func TestAnABTestSplitsEmailRecipientsByAStableHash(t *testing.T) {
	client := tests.New(t)
	for range 60 {
		smsCustomer(client, "Ankara", true)
	}
	c, _ := scheduledCampaign(t, client, []models.Channel{models.Email}, true)

	startSending(t, client, c.ID)

	contents, err := model.Query[models.CampaignContent]().WhereEq("campaign_id", c.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	variantOf := map[int64]models.Variant{}
	for _, content := range contents {
		variantOf[content.ID] = content.Variant
	}

	counts := map[models.Variant]int{}
	for _, m := range messagesOf(t, client, c.ID) {
		variant := variantOf[m.CampaignContentID]
		counts[variant]++
		want := models.VariantA
		if md5.Sum([]byte(fmt.Sprintf("%d:%d", c.ID, m.CustomerID)))[0]%2 == 1 {
			want = models.VariantB
		}
		if variant != want || !strings.HasSuffix(m.IdempotencyKey, ":"+string(want)) {
			t.Errorf("customer %d got variant %s (key %q), want %s", m.CustomerID, variant, m.IdempotencyKey, want)
		}
	}
	if counts[models.VariantA]+counts[models.VariantB] != 60 || counts[models.VariantA] < 18 || counts[models.VariantB] < 18 {
		t.Errorf("split = %v, want about 30 each", counts)
	}
}

func TestACancelledCampaignIsNotSent(t *testing.T) {
	client := tests.New(t)
	smsCustomer(client, "Ankara", false)
	c, _ := scheduledCampaign(t, client, []models.Channel{models.SMS}, false)
	if err := campaigns.Cancel(client.Context(), c.ID); err != nil {
		t.Fatal(err)
	}

	if started := startSending(t, client, c.ID); started.Proceed {
		t.Errorf("started = %+v, want no send", started)
	}
	client.AssertDatabaseMissing("messages", db.Values{"campaign_id": c.ID})
}
