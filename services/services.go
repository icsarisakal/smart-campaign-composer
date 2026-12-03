package services

import (
	"context"
	"strconv"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/activity"
	"app/delivery"
	"app/llm"
	"app/models"
)

type Services struct {
	LLM      *llm.Service
	Delivery *delivery.Service
	// SummaryWindow is how long after sending a campaign's results are summarised
	// on their own (SUMMARY_WINDOW, a Go duration such as 48h).
	SummaryWindow time.Duration
	// Activity buffers this process's campaign timeline lines until the next flush.
	Activity *activity.Buffer
	// MetricsAddr is where a queue worker serves its metrics (METRICS_ADDR).
	MetricsAddr string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		LLM:           newLLM(env),
		Delivery:      newDelivery(env),
		SummaryWindow: env.Value("SUMMARY_WINDOW", 48*time.Hour, time.ParseDuration),
		Activity:      &activity.Buffer{},
		MetricsAddr:   env.String("METRICS_ADDR", ":9464"),
	}
}

// DeliveryService lets the delivery package reach its service without importing
// this one.
func (s *Services) DeliveryService() *delivery.Service {
	return s.Delivery
}

// ActivityBuffer lets the activity package reach its buffer without importing this
// one.
func (s *Services) ActivityBuffer() *activity.Buffer {
	return s.Activity
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// newLLM uses Claude when an API key is set. Without a key, or with LLM_DRIVER=mock, it
// uses the mock Claude that answers every prompt, so the flow runs without an API key.
// LLM_DRIVER=fake asks for the scripted fake that tests use; it has no replies queued,
// so it fails every call a test does not script. LLM_MODEL and LLM_FALLBACK_MODEL ("none" turns it off) set the defaults that apply
// until the settings panel saves a choice.
func newLLM(env *config.Env) *llm.Service {
	defaults := llm.DefaultSettings
	if m, ok := llm.ParseModel(env.String("LLM_MODEL", "")); ok {
		defaults.Model = m
	}
	switch fallback := env.String("LLM_FALLBACK_MODEL", ""); fallback {
	case "none":
		defaults.Fallback = ""
	default:
		if m, ok := llm.ParseModel(fallback); ok {
			defaults.Fallback = m
		}
	}
	if defaults.Fallback == defaults.Model {
		defaults.Fallback = ""
	}

	var client llm.Client
	key := env.String("ANTHROPIC_API_KEY", "")
	switch driver := env.String("LLM_DRIVER", "anthropic"); {
	case driver == "fake":
		client = llm.NewFake()
	case driver == "anthropic" && key != "":
		client = llm.NewAnthropic(key, time.Duration(env.Int("LLM_TIMEOUT", 120))*time.Second)
	default:
		client = llm.NewMock()
	}

	return &llm.Service{Client: client, Defaults: defaults}
}

// newDelivery sends through the mock provider, or the recording fake when
// DELIVERY_DRIVER=fake (tests). The send rates and the chunk size come from the
// environment; WEBHOOK_SECRET signs the providers' event webhooks.
func newDelivery(env *config.Env) *delivery.Service {
	service := &delivery.Service{
		Limits: delivery.Limits{
			SMS:   env.Int("SEND_SMS_PER_SECOND", 50),
			Email: env.Int("SEND_EMAIL_PER_SECOND", 100),
		},
		ChunkSize:     env.Int("SEND_CHUNK_SIZE", 1000),
		WebhookSecret: env.String("WEBHOOK_SECRET", ""),
	}

	if env.String("DELIVERY_DRIVER", "mock") == "fake" {
		fake := delivery.NewFake()
		service.SMS, service.Email = fake, fake

		return service
	}

	mock := &delivery.Mock{
		PermanentErrorRate: env.Value("MOCK_PERMANENT_ERROR_RATE", 0.01, parseRate),
		TransientErrorRate: env.Value("MOCK_TRANSIENT_ERROR_RATE", 0.002, parseRate),
		WebhookURL:         env.String("MOCK_WEBHOOK_URL", "http://127.0.0.1:8000"),
	}
	if env.Bool("MOCK_EVENTS", true) {
		mock.Events = map[models.Channel]delivery.EventRates{
			models.SMS:   env.Value("MOCK_SMS_EVENTS", delivery.DefaultSMSRates, eventRates(delivery.DefaultSMSRates)),
			models.Email: env.Value("MOCK_EMAIL_EVENTS", delivery.DefaultEmailRates, eventRates(delivery.DefaultEmailRates)),
		}
	}
	service.SMS, service.Email = mock, mock

	return service
}

func parseRate(value string) (float64, error) {
	return strconv.ParseFloat(value, 64)
}

func eventRates(defaults delivery.EventRates) func(string) (delivery.EventRates, error) {
	return func(value string) (delivery.EventRates, error) {
		return delivery.ParseRates(value, defaults)
	}
}
