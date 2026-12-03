package delivery

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"app/models"
)

// Event is what a provider reports about a message it sent, as its webhook body.
type Event struct {
	ProviderEventID   string                  `json:"provider_event_id"`
	ProviderMessageID string                  `json:"provider_message_id"`
	Event             models.MessageEventType `json:"event"`
	OccurredAt        time.Time               `json:"occurred_at"`
	Data              map[string]any          `json:"data,omitempty"`
}

// SignatureHeader carries the webhook body's signature.
const SignatureHeader = "X-Signature"

// Sign is the hex HMAC-SHA256 of body under secret.
func Sign(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)

	return hex.EncodeToString(mac.Sum(nil))
}

// Verify reports whether signature signs body. Without a secret nothing verifies,
// so a missing WEBHOOK_SECRET rejects every webhook instead of accepting them all.
func Verify(secret string, body []byte, signature string) bool {
	if secret == "" || signature == "" {
		return false
	}

	return hmac.Equal([]byte(Sign(secret, body)), []byte(signature))
}

// EventRates are the shares of sent messages the mock reports each event for.
// Failed is what is left after Delivered. Opens only happen to e-mail.
type EventRates struct {
	Delivered    float64
	Opened       float64
	Clicked      float64
	Converted    float64
	Unsubscribed float64
}

var (
	DefaultSMSRates   = EventRates{Delivered: 0.95, Clicked: 0.08, Converted: 0.02, Unsubscribed: 0.005}
	DefaultEmailRates = EventRates{Delivered: 0.97, Opened: 0.35, Clicked: 0.06, Converted: 0.015, Unsubscribed: 0.003}
)

// ParseRates reads rates such as "delivered=0.95,clicked=0.08" over defaults.
func ParseRates(value string, defaults EventRates) (EventRates, error) {
	rates := defaults
	for pair := range strings.SplitSeq(value, ",") {
		if strings.TrimSpace(pair) == "" {
			continue
		}
		name, raw, ok := strings.Cut(pair, "=")
		rate, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
		if !ok || err != nil || rate < 0 || rate > 1 {
			return defaults, fmt.Errorf("delivery: %q is not event=rate with a rate from 0 to 1", pair)
		}
		switch strings.TrimSpace(name) {
		case "delivered":
			rates.Delivered = rate
		case "opened":
			rates.Opened = rate
		case "clicked":
			rates.Clicked = rate
		case "converted":
			rates.Converted = rate
		case "unsubscribed":
			rates.Unsubscribed = rate
		default:
			return defaults, fmt.Errorf("delivery: unknown event %q", name)
		}
	}

	return rates, nil
}
