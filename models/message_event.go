package models

import (
	"time"

	"go.laravel.com/db"
)

type MessageEventType string

const (
	EventDelivered    MessageEventType = "delivered"
	EventOpened       MessageEventType = "opened"
	EventClicked      MessageEventType = "clicked"
	EventConverted    MessageEventType = "converted"
	EventUnsubscribed MessageEventType = "unsubscribed"
	EventFailed       MessageEventType = "failed"
)

type MessageEvent struct {
	ID              int64                   `json:"id"`
	MessageID       int64                   `json:"message_id"`
	Type            MessageEventType        `json:"type"`
	Payload         db.JSON[map[string]any] `json:"payload"`
	ProviderEventID *string                 `json:"provider_event_id"`
	OccurredAt      time.Time               `json:"occurred_at"`
	CreatedAt       time.Time               `json:"created_at"`

	Message *Message `json:"message,omitzero" model:"belongs_to"`
}
