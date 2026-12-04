// Package metrics holds the application's Prometheus metrics (design.md §8): send
// rate and outcomes, provider and chunk timings, webhook events, Claude calls with
// their latency, tokens and cost, and gauges read from the database such as queue
// depth. The server serves them at /api/metrics; a queue worker, which has no HTTP
// server, serves them on METRICS_ADDR. Prometheus scrapes both.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Registry holds every metric of the process.
var Registry = prometheus.NewRegistry()

var factory = promauto.With(Registry)

func init() {
	Registry.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	startAtZero()
}

// startAtZero exports the series the dashboards add up at 0 from the start. A
// series that first appears at, say, 1,000 after a burst of sends would make
// increase() miss that burst, and the overview's totals and delivery rate with it.
func startAtZero() {
	channels := []string{"sms", "email"}
	for _, ch := range channels {
		for _, result := range []string{"sent", "failed", "retry", "skipped"} {
			MessagesSent.WithLabelValues(ch, result)
		}
		for _, event := range []string{"delivered", "failed", "opened", "clicked", "converted", "unsubscribed"} {
			WebhookEvents.WithLabelValues(ch, event, "recorded")
		}
	}
	for _, model := range []string{"claude-opus-5-5", "claude-sonnet-5-5", "claude-haiku-5-5", "mock"} {
		for _, step := range []string{"plan", "segment", "content", "theme", "summary"} {
			for _, status := range []string{"succeeded", "invalid", "failed"} {
				LLMRequests.WithLabelValues(step, model, status)
			}
			LLMDuration.WithLabelValues(step, model)
		}
		LLMCost.WithLabelValues(model)
	}
}

var (
	// MessagesSent counts messages by channel and what became of them at send time:
	// sent, failed (rejected by the provider), retry (to be tried again) or skipped.
	MessagesSent = factory.NewCounterVec(prometheus.CounterOpts{
		Name: "scc_messages_total",
		Help: "Campaign messages handled at send time, by channel and result.",
	}, []string{"channel", "result"})

	// ProviderSend times one call to a provider.
	ProviderSend = factory.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "scc_provider_send_seconds",
		Help:    "Duration of one send call to an SMS or e-mail provider.",
		Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5},
	}, []string{"channel"})

	// Throttled counts the times a chunk met the provider's rate limit: waited in
	// place, or released back to the queue.
	Throttled = factory.NewCounterVec(prometheus.CounterOpts{
		Name: "scc_send_throttled_total",
		Help: "Rate limit hits while sending, by channel and outcome.",
	}, []string{"channel", "outcome"})

	// ChunkDuration times one run of a send chunk.
	ChunkDuration = factory.NewHistogram(prometheus.HistogramOpts{
		Name:    "scc_send_chunk_seconds",
		Help:    "Duration of one run of a send chunk job.",
		Buckets: prometheus.ExponentialBuckets(0.1, 2, 12),
	})

	// WebhookEvents counts provider events by channel, type and outcome: recorded,
	// duplicate, unknown (no such message), unauthorized or invalid.
	WebhookEvents = factory.NewCounterVec(prometheus.CounterOpts{
		Name: "scc_webhook_events_total",
		Help: "Provider webhook events, by channel, event and outcome.",
	}, []string{"channel", "event", "outcome"})

	// LLMRequests counts Claude calls by step, model and status (succeeded, invalid
	// output, failed).
	LLMRequests = factory.NewCounterVec(prometheus.CounterOpts{
		Name: "scc_llm_requests_total",
		Help: "Claude calls, by step, model and status.",
	}, []string{"step", "model", "status"})

	// LLMDuration times Claude calls.
	LLMDuration = factory.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "scc_llm_request_seconds",
		Help:    "Duration of one Claude call.",
		Buckets: []float64{1, 2, 5, 10, 15, 20, 30, 45, 60, 90, 120, 180},
	}, []string{"step", "model"})

	// LLMTokens counts tokens by model and kind: input, output, cache_read,
	// cache_write.
	LLMTokens = factory.NewCounterVec(prometheus.CounterOpts{
		Name: "scc_llm_tokens_total",
		Help: "Claude tokens, by model and kind.",
	}, []string{"model", "kind"})

	// LLMCost sums the cost of Claude calls in US dollars.
	LLMCost = factory.NewCounterVec(prometheus.CounterOpts{
		Name: "scc_llm_cost_usd_total",
		Help: "Cost of Claude calls in US dollars, by model.",
	}, []string{"model"})

	// QueueJobs is the queue's depth by queue and state: pending, delayed or reserved.
	QueueJobs = factory.NewGaugeVec(prometheus.GaugeOpts{
		Name: "scc_queue_jobs",
		Help: "Jobs on the queue, by queue and state.",
	}, []string{"queue", "state"})

	// FailedJobs is how many jobs failed for good and wait in failed_jobs.
	FailedJobs = factory.NewGauge(prometheus.GaugeOpts{
		Name: "scc_failed_jobs",
		Help: "Jobs in the failed jobs table.",
	})

	// ClientErrors counts JavaScript errors the browser reported, by where they were
	// caught: an error boundary, window.onerror or an unhandled promise rejection.
	ClientErrors = factory.NewCounterVec(prometheus.CounterOpts{
		Name: "scc_client_errors_total",
		Help: "JavaScript errors reported by the browser, by source.",
	}, []string{"source"})

	// Campaigns counts campaigns by status and stage.
	Campaigns = factory.NewGaugeVec(prometheus.GaugeOpts{
		Name: "scc_campaigns",
		Help: "Campaigns, by status and stage.",
	}, []string{"status", "stage"})
)
