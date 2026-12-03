package models

import (
	"time"

	"go.laravel.com/db"
)

type EventType string

const (
	SessionStart EventType = "session_start"
	ProductView  EventType = "product_view"
	Search       EventType = "search"
	AddToCart    EventType = "add_to_cart"
	WishlistAdd  EventType = "wishlist_add"
	Purchase     EventType = "purchase"
)

type CustomerEvent struct {
	ID         int64                   `json:"id"`
	CustomerID int64                   `json:"customer_id"`
	EventType  EventType               `json:"event_type"`
	Properties db.JSON[map[string]any] `json:"properties"`
	OccurredAt time.Time               `json:"occurred_at"`
	CreatedAt  time.Time               `json:"created_at"`

	Customer *Customer `json:"customer,omitzero" model:"belongs_to"`
}
