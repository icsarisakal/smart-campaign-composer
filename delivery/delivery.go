// Package delivery is the boundary to the SMS and e-mail providers: what a message
// is, how a provider answers, and the mock that stands in for real providers here.
// The framework's own sms package only speaks Telnyx and its mail package has no
// SMTP, so campaign messages go through these interfaces instead.
package delivery

import (
	"context"

	laravel "go.laravel.com"

	"app/models"
)

// SMS is one text message, already personalised and ending with the opt-out text.
type SMS struct {
	To             string
	Text           string
	IdempotencyKey string
}

// Email is one e-mail, already personalised.
type Email struct {
	To             string
	Subject        string
	HTML           string
	Text           string
	IdempotencyKey string
}

// SMSSender sends a text message and returns the provider's message ID. A provider
// that sees an idempotency key again returns the first message's ID and sends nothing.
type SMSSender interface {
	SendSMS(ctx context.Context, m SMS) (string, error)
}

// EmailSender sends an e-mail and returns the provider's message ID, with the same
// idempotency rule as SMSSender.
type EmailSender interface {
	SendEmail(ctx context.Context, m Email) (string, error)
}

// PermanentError is a message the provider will never accept, such as an invalid
// address: the message fails and sending goes on with the next one.
type PermanentError struct {
	Reason string
}

func (e *PermanentError) Error() string { return "provider rejected the message: " + e.Reason }

// TransientError is a provider that cannot take the message right now (429, 5xx):
// the same message may succeed later.
type TransientError struct {
	Err error
}

func (e *TransientError) Error() string { return "provider unavailable: " + e.Err.Error() }
func (e *TransientError) Unwrap() error { return e.Err }

// Limits are the providers' send rates, in messages per second.
type Limits struct {
	SMS   int
	Email int
}

// Of returns the rate of ch.
func (l Limits) Of(ch models.Channel) int {
	if ch == models.SMS {
		return l.SMS
	}

	return l.Email
}

// Service holds the providers and how campaigns are sent through them.
type Service struct {
	SMS   SMSSender
	Email EmailSender
	// Limits keep every worker together under the providers' rates.
	Limits Limits
	// ChunkSize is how many messages one send job takes.
	ChunkSize int
	// WebhookSecret signs the providers' event webhooks.
	WebhookSecret string
}

// From returns the application's delivery service. The application's services
// expose it through DeliveryService, so this package needs no import of them.
func From(ctx context.Context) *Service {
	return laravel.ServicesOf[interface{ DeliveryService() *Service }](ctx).DeliveryService()
}
