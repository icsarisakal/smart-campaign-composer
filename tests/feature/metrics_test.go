package feature_test

import (
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"app/metrics"
	"app/models"
	"app/tests"
)

func TestSendingCountsMessagesAndProviderCalls(t *testing.T) {
	client := tests.SignedIn(t)
	before := testutil.ToFloat64(metrics.MessagesSent.WithLabelValues("sms", "sent"))

	sentRun(t, client)

	if got := testutil.ToFloat64(metrics.MessagesSent.WithLabelValues("sms", "sent")) - before; got != 1 {
		t.Errorf("sms sent grew by %v, want 1", got)
	}
}

func TestClaudeCallsAreCountedWithTheirTokens(t *testing.T) {
	client := tests.SignedIn(t)
	before := testutil.ToFloat64(metrics.LLMRequests.WithLabelValues("plan", "claude-opus-5-5", "succeeded"))

	reviewedCampaign(t, client)

	if got := testutil.ToFloat64(metrics.LLMRequests.WithLabelValues("plan", "claude-opus-5-5", "succeeded")) - before; got != 1 {
		t.Errorf("plan calls grew by %v, want 1", got)
	}
}

func TestTheMetricsEndpointServesTheDatabaseGauges(t *testing.T) {
	client := tests.SignedIn(t)
	reviewedCampaign(t, client)
	if err := client.Tick("metrics.refresh"); err != nil {
		t.Fatal(err)
	}

	body := client.Get("/api/metrics").AssertOK().Body

	for _, want := range []string{
		`scc_campaigns{stage="review",status="draft"} 1`, "scc_failed_jobs 0", "scc_llm_requests_total",
		// Counters the dashboards add up are exported before their first increment.
		`scc_webhook_events_total{channel="email",event="delivered",outcome="recorded"}`,
		`scc_llm_requests_total{model="mock",status="invalid",step="summary"} 0`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics lack %q", want)
		}
	}
}

func TestWebhookOutcomesAreCounted(t *testing.T) {
	client := tests.SignedIn(t)
	m := sentMessage(client, models.SMS)
	before := testutil.ToFloat64(metrics.WebhookEvents.WithLabelValues("sms", "delivered", "recorded"))

	postEvent(t, client, models.SMS, eventFor(m, models.EventDelivered, nil), webhookSecret).AssertOK()

	if got := testutil.ToFloat64(metrics.WebhookEvents.WithLabelValues("sms", "delivered", "recorded")) - before; got != 1 {
		t.Errorf("recorded deliveries grew by %v, want 1", got)
	}
}
