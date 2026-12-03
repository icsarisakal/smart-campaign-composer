package feature_test

import (
	"crypto/md5"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/workflowtest"

	"app/campaigns"
	"app/database/factories"
	"app/delivery"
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

	run := startLifecycle(client, c.ID)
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
	client := tests.SignedIn(t)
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
	client := tests.SignedIn(t)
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
	client := tests.SignedIn(t)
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

func providerFake(client *laraveltest.Client) *delivery.Fake {
	return delivery.From(client.Context()).SMS.(*delivery.Fake)
}

// queuedCampaign schedules a campaign on channels and writes its messages.
func queuedCampaign(t *testing.T, client *laraveltest.Client, channels []models.Channel) (models.Campaign, []models.Message) {
	t.Helper()
	c, _ := scheduledCampaign(t, client, channels, false)
	startSending(t, client, c.ID)

	return c, messagesOf(t, client, c.ID)
}

func chunkOf(c models.Campaign, messages []models.Message) sending.SendChunk {
	ids := make([]int64, 0, len(messages))
	for _, m := range messages {
		ids = append(ids, m.ID)
	}

	return sending.SendChunk{CampaignID: c.ID, MessageIDs: ids}
}

func message(t *testing.T, client *laraveltest.Client, id int64) models.Message {
	t.Helper()
	m, err := model.Find[models.Message](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return m
}

func TestASendChunkPersonalisesAndSendsEachMessageOnce(t *testing.T) {
	client := tests.SignedIn(t)
	customer := smsCustomer(client, "Ankara", false)
	c, messages := queuedCampaign(t, client, []models.Channel{models.SMS})
	if _, err := db.Table("campaign_contents").WhereEq("campaign_id", c.ID).
		Update(client.Context(), db.Values{"body_text": "{{ad}}, kışa %20 indirim!"}); err != nil {
		t.Fatal(err)
	}

	client.Attempt(chunkOf(c, messages)).AssertSucceeded()
	client.Attempt(chunkOf(c, messages)).AssertSucceeded()

	fake := providerFake(client)
	if len(fake.SMS) != 1 || fake.SMS[0].Text != customer.FirstName+", kışa %20 indirim! Iptal icin RET yazip 3333'e gonderin." ||
		fake.SMS[0].To != *customer.Phone {
		t.Fatalf("sent %+v", fake.SMS)
	}
	got := message(t, client, messages[0].ID)
	if got.Status != models.MessageSent || got.ProviderMsgID == nil || got.SentAt == nil || got.Attempts != 1 {
		t.Errorf("message = %s, provider id %v, sent at %v, attempts %d", got.Status, got.ProviderMsgID, got.SentAt, got.Attempts)
	}
}

func TestASendChunkFillsTheNameAndUnsubscribeLinkOfAnEmail(t *testing.T) {
	client := tests.SignedIn(t)
	customer := smsCustomer(client, "Ankara", true)
	c, messages := queuedCampaign(t, client, []models.Channel{models.Email})

	client.Attempt(chunkOf(c, messages)).AssertSucceeded()

	emails := providerFake(client).Emails
	if len(emails) != 1 {
		t.Fatalf("sent %d e-mails, want 1", len(emails))
	}
	link := sending.UnsubscribeLink("https://shop.example.com/abonelik/iptal", messages[0].ID, delivery.From(client.Context()).WebhookSecret)
	if !strings.Contains(emails[0].HTML, customer.FirstName+", kış bakımı zamanı") || strings.Contains(emails[0].HTML, "{{ad}}") {
		t.Errorf("the e-mail does not greet %s:\n%s", customer.FirstName, emails[0].HTML)
	}
	if !strings.Contains(emails[0].HTML, link) || !strings.Contains(emails[0].Text, link) {
		t.Errorf("the e-mail does not carry the recipient's unsubscribe link %q:\n%s", link, emails[0].Text)
	}
}

func TestASendChunkFailsARejectedMessageAndGoesOn(t *testing.T) {
	client := tests.SignedIn(t)
	rejected := smsCustomer(client, "Ankara", false)
	smsCustomer(client, "Ankara", false)
	c, messages := queuedCampaign(t, client, []models.Channel{models.SMS})
	providerFake(client).FailFor(*rejected.Phone, &delivery.PermanentError{Reason: "invalid phone number"})

	client.Attempt(chunkOf(c, messages)).AssertSucceeded()

	client.AssertDatabaseHas("messages", db.Values{"customer_id": rejected.ID, "status": "failed", "attempts": 1})
	client.AssertDatabaseCount("messages", 2)
	if n := providerFake(client).Sent(); n != 1 {
		t.Errorf("sent %d, want the other message", n)
	}
}

func TestASendChunkGoesOnPastAMessageTheProviderCannotTakeAndRetriesIt(t *testing.T) {
	client := tests.SignedIn(t)
	busy := smsCustomer(client, "Ankara", false)
	smsCustomer(client, "Ankara", false)
	c, messages := queuedCampaign(t, client, []models.Channel{models.SMS})
	providerFake(client).FailFor(*busy.Phone, &delivery.TransientError{Err: errors.New("503")})

	client.Attempt(chunkOf(c, messages)).AssertFailed()
	client.AssertDatabaseHas("messages", db.Values{"customer_id": busy.ID, "status": "queued", "attempts": 1})
	if n := providerFake(client).Sent(); n != 1 {
		t.Errorf("sent %d in the first attempt, want the other message", n)
	}

	client.Attempt(chunkOf(c, messages)).AssertSucceeded()
	client.AssertDatabaseHas("messages", db.Values{"customer_id": busy.ID, "status": "sent", "attempts": 2})
}

func TestASendChunkStopsWhenTheProviderKeepsFailing(t *testing.T) {
	client := tests.SignedIn(t)
	for range 7 {
		customer := smsCustomer(client, "Ankara", false)
		providerFake(client).FailFor(*customer.Phone, &delivery.TransientError{Err: errors.New("503")})
	}
	c, messages := queuedCampaign(t, client, []models.Channel{models.SMS})

	client.Attempt(chunkOf(c, messages)).AssertFailed()

	tried, err := model.Query[models.Message]().WhereEq("campaign_id", c.ID).WhereEq("attempts", 1).Count(client.Context())
	if err != nil || tried != 5 {
		t.Errorf("tried %d messages, %v; want the chunk to stop after 5 failures in a row", tried, err)
	}
}

func TestASendChunkGoesBackOnTheQueueAtTheRateLimit(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	smsCustomer(client, "Ankara", false)
	c, messages := queuedCampaign(t, client, []models.Channel{models.SMS})
	delivery.From(client.Context()).Limits.SMS = 1

	client.Attempt(chunkOf(c, messages)).AssertReleased()

	if n := providerFake(client).Sent(); n != 1 {
		t.Errorf("sent %d before the limit, want 1", n)
	}
	client.Travel(2 * time.Second)
	client.Attempt(chunkOf(c, messages)).AssertSucceeded()
	if n := providerFake(client).Sent(); n != 2 {
		t.Errorf("sent %d after the wait, want 2", n)
	}
}

func TestASendChunkSkipsMessagesThatMayNoLongerBeSent(t *testing.T) {
	client := tests.SignedIn(t)
	withdrawn := smsCustomer(client, "Ankara", false)
	suppressed := smsCustomer(client, "Ankara", false)
	capped := smsCustomer(client, "Ankara", false)
	smsCustomer(client, "Ankara", false)
	c, messages := queuedCampaign(t, client, []models.Channel{models.SMS})

	if _, err := db.Table("customer_consents").WhereEq("customer_id", withdrawn.ID).
		Update(client.Context(), db.Values{"status": models.OptOut}); err != nil {
		t.Fatal(err)
	}
	suppress(t, client, models.SMS, *suppressed.Phone)
	client.Create(factories.Message.For("customer", capped), func(m *models.Message) { m.SentAt = new(client.Now()) })

	client.Attempt(chunkOf(c, messages)).AssertSucceeded()

	client.AssertDatabaseHas("messages", db.Values{"customer_id": withdrawn.ID, "status": "skipped", "error": "izin geri çekildi"})
	client.AssertDatabaseHas("messages", db.Values{"customer_id": suppressed.ID, "status": "skipped", "error": "adres kara listede"})
	client.AssertDatabaseHas("messages", db.Values{"campaign_id": c.ID, "customer_id": capped.ID, "status": "skipped", "error": "frekans sınırı"})
	if n := providerFake(client).Sent(); n != 1 {
		t.Errorf("sent %d, want only the eligible customer", n)
	}
}

func TestASendChunkSendsNothingForACancelledCampaign(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	c, messages := queuedCampaign(t, client, []models.Channel{models.SMS})
	if _, err := db.Table("campaigns").WhereEq("id", c.ID).Update(client.Context(), db.Values{"status": models.Cancelled}); err != nil {
		t.Fatal(err)
	}

	client.Attempt(chunkOf(c, messages)).AssertSucceeded()

	client.AssertDatabaseHas("messages", db.Values{"campaign_id": c.ID, "status": "skipped", "error": "kampanya iptal edildi"})
	if n := providerFake(client).Sent(); n != 0 {
		t.Errorf("sent %d messages of a cancelled campaign", n)
	}
}

func TestCancellingDuringSendingSkipsTheRestAndStopsTheBatch(t *testing.T) {
	client := tests.SignedIn(t, laraveltest.Queue("database"))
	smsCustomer(client, "Ankara", false)
	smsCustomer(client, "Ankara", false)
	c, _ := queuedCampaign(t, client, []models.Channel{models.SMS})
	if err := sending.Dispatch(client.Context(), c.ID); err != nil {
		t.Fatal(err)
	}

	if err := campaigns.Cancel(client.Context(), c.ID); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("messages", db.Values{"campaign_id": c.ID, "status": "queued"})
	client.AssertDatabaseHas("messages", db.Values{"campaign_id": c.ID, "status": "skipped", "error": campaigns.CancelledReason})
	batch, found, err := queue.FindBatch(client.Context(), queue.BatchID(*campaign(t, client, c.ID).SendBatchID))
	if err != nil || !found || !batch.Cancelled() {
		t.Errorf("batch = %+v, found %v, %v; want it cancelled", batch, found, err)
	}
}

func TestACampaignWithEveryMessageFailedIsStillSent(t *testing.T) {
	client := tests.SignedIn(t)
	customer := smsCustomer(client, "Ankara", false)
	c, run := scheduledCampaign(t, client, []models.Channel{models.SMS}, false)
	providerFake(client).FailFor(*customer.Phone, &delivery.PermanentError{Reason: "invalid phone number"})

	client.Travel(2 * time.Hour)
	run.Advance().AssertStepRan("send.complete")

	if got := campaign(t, client, c.ID); got.Status != models.Sent {
		t.Errorf("status = %s, want sent", got.Status)
	}
	client.AssertDatabaseHas("messages", db.Values{"campaign_id": c.ID, "status": "failed"})
}
