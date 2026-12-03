package delivery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"

	"app/models"
)

// Mock is the provider used outside tests: it accepts messages without sending
// them, rejects a small share as a real provider would, and remembers each
// idempotency key so a retried send returns the first message's ID.
type Mock struct {
	// PermanentErrorRate is the share of messages rejected for good (0–1).
	PermanentErrorRate float64
	// TransientErrorRate is the share of sends that fail for the moment (0–1).
	TransientErrorRate float64

	sent sync.Map
}

func (m *Mock) SendSMS(ctx context.Context, msg SMS) (string, error) {
	return m.send(ctx, models.SMS, msg.IdempotencyKey)
}

func (m *Mock) SendEmail(ctx context.Context, msg Email) (string, error) {
	return m.send(ctx, models.Email, msg.IdempotencyKey)
}

func (m *Mock) send(ctx context.Context, ch models.Channel, key string) (string, error) {
	if id, ok := m.sent.Load(key); ok {
		return id.(string), nil
	}

	roll := rand.Float64()
	switch {
	case roll < m.TransientErrorRate:
		return "", &TransientError{Err: errors.New("mock provider: 503 service unavailable")}
	case roll < m.TransientErrorRate+m.PermanentErrorRate:
		return "", &PermanentError{Reason: invalidAddress(ch)}
	}

	id := fmt.Sprintf("mock-%s-%s", ch, digest(key)[:24])
	m.sent.Store(key, id)

	return id, nil
}

func invalidAddress(ch models.Channel) string {
	if ch == models.SMS {
		return "invalid phone number"
	}

	return "invalid e-mail address"
}

func digest(s string) string {
	sum := sha256.Sum256([]byte(s))

	return hex.EncodeToString(sum[:])
}
