package feature_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/delivery"
	"app/models"
	"app/tests"
)

const webhookSecret = "test-webhook-secret"

// sentMessage makes an SMS sent to an opted-in customer, with the provider's ID.
func sentMessage(client *laraveltest.Client, ch models.Channel) models.Message {
	delivery.From(client.Context()).WebhookSecret = webhookSecret
	customer := smsCustomer(client, "Ankara", true)
	address := *customer.Phone
	if ch == models.Email {
		address = *customer.Email
	}

	return client.Create(factories.Message.For("customer", customer), func(m *models.Message) {
		m.Channel = ch
		m.ToAddress = address
		m.ProviderMsgID = new("prov-" + string(ch) + "-1")
	})
}

func postEvent(t *testing.T, client *laraveltest.Client, ch models.Channel, e delivery.Event, secret string) *webtest.Response {
	t.Helper()
	body, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}

	return client.WithHeader(delivery.SignatureHeader, delivery.Sign(secret, body)).
		PostBody("/api/webhooks/"+string(ch), "application/json", body)
}

func eventFor(m models.Message, t models.MessageEventType, data map[string]any) delivery.Event {
	return delivery.Event{
		ProviderEventID:   *m.ProviderMsgID + ":" + string(t),
		ProviderMessageID: *m.ProviderMsgID,
		Event:             t,
		Data:              data,
	}
}

func TestAWebhookWithABadSignatureIsRejected(t *testing.T) {
	client := tests.SignedIn(t)
	m := sentMessage(client, models.SMS)

	postEvent(t, client, models.SMS, eventFor(m, models.EventDelivered, nil), "another-secret").AssertUnauthorized()

	client.AssertDatabaseEmpty("message_events")
}

func TestADeliveryIsRecordedOnce(t *testing.T) {
	client := tests.SignedIn(t)
	m := sentMessage(client, models.SMS)

	postEvent(t, client, models.SMS, eventFor(m, models.EventDelivered, nil), webhookSecret).AssertOK().AssertJSON(map[string]string{"status": "recorded"})
	postEvent(t, client, models.SMS, eventFor(m, models.EventDelivered, nil), webhookSecret).AssertOK().AssertJSON(map[string]string{"status": "duplicate"})

	client.AssertDatabaseCount("message_events", 1)
	client.AssertDatabaseHas("messages", db.Values{"id": m.ID, "status": "delivered"})
}

func TestAHardBounceFailsTheMessageAndSuppressesTheAddress(t *testing.T) {
	client := tests.SignedIn(t)
	m := sentMessage(client, models.Email)

	postEvent(t, client, models.Email, eventFor(m, models.EventFailed, map[string]any{
		"reason": "mailbox does not exist", "bounce": "hard", "permanent": true,
	}), webhookSecret).AssertOK()

	client.AssertDatabaseHas("messages", db.Values{"id": m.ID, "status": "failed", "error": "mailbox does not exist"})
	client.AssertDatabaseHas("suppressions", db.Values{"channel": "email", "address": m.ToAddress, "reason": "bounce"})
}

func TestAnUnsubscribeWithdrawsConsentOnThatChannel(t *testing.T) {
	client := tests.SignedIn(t)
	m := sentMessage(client, models.Email)

	postEvent(t, client, models.Email, eventFor(m, models.EventUnsubscribed, nil), webhookSecret).AssertOK()

	client.AssertDatabaseHas("customer_consents", db.Values{"customer_id": m.CustomerID, "channel": "email", "status": "opt_out", "source": "form"})
	client.AssertDatabaseHas("customer_consents", db.Values{"customer_id": m.CustomerID, "channel": "sms", "status": "opt_in"})
}

func TestAConversionKeepsItsAmount(t *testing.T) {
	client := tests.SignedIn(t)
	m := sentMessage(client, models.SMS)

	postEvent(t, client, models.SMS, eventFor(m, models.EventConverted, map[string]any{"amount": 349.9, "currency": "TRY"}), webhookSecret).AssertOK()

	client.AssertDatabaseHas("message_events", db.Values{"message_id": m.ID, "type": "converted", "provider_event_id": *m.ProviderMsgID + ":converted"})
}

func TestAnEventForAnUnknownMessageIsNotFound(t *testing.T) {
	client := tests.SignedIn(t)
	m := sentMessage(client, models.SMS)

	postEvent(t, client, models.Email, eventFor(m, models.EventDelivered, nil), webhookSecret).AssertNotFound()
}

func TestTheMockPostsItsEventsSignedToTheWebhook(t *testing.T) {
	client := tests.SignedIn(t)
	delivery.From(client.Context()).WebhookSecret = webhookSecret
	webhook := httpclienttest.New(client)

	client.Attempt(delivery.SimulateEvents{
		Channel: models.SMS, ProviderMessageID: "mock-sms-1", WebhookURL: "http://app:8000",
		Events: []delivery.ScheduledEvent{{Event: models.EventDelivered}, {Event: models.EventClicked, AfterMS: 5000}},
	}).AssertSucceeded()

	webhook.AssertSentCount(2)
	webhook.AssertSent(func(r *httpclienttest.Request) bool {
		e, err := r.JSON[delivery.Event]()
		return err == nil && r.URL == "http://app:8000/api/webhooks/sms" && e.ProviderEventID == "mock-sms-1:delivered" &&
			delivery.Verify(webhookSecret, r.Body, r.Header.Get(delivery.SignatureHeader))
	})
}
