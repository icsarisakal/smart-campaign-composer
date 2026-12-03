package models

import (
	"time"

	"go.laravel.com/db"
)

// Actor is who made a change: the marketer, the application on its own, or Claude.
type Actor string

const (
	ByUser   Actor = "user"
	BySystem Actor = "system"
	ByAI     Actor = "ai"
)

// AuditLog is one recorded change. The table is append-only.
type AuditLog struct {
	ID         int64                   `json:"id"`
	EntityType string                  `json:"entity_type"`
	EntityID   int64                   `json:"entity_id"`
	Action     string                  `json:"action"`
	Actor      Actor                   `json:"actor"`
	UserID     *int64                  `json:"user_id"`
	Diff       db.JSON[map[string]any] `json:"diff"`
	CreatedAt  time.Time               `json:"created_at"`
}

// ActivityLog is one line of a campaign's timeline.
type ActivityLog struct {
	ID         int64                   `json:"id"`
	CampaignID *int64                  `json:"campaign_id"`
	Type       string                  `json:"type"`
	Message    string                  `json:"message"`
	Properties db.JSON[map[string]any] `json:"properties"`
	Actor      Actor                   `json:"actor"`
	CreatedAt  time.Time               `json:"created_at"`
}
