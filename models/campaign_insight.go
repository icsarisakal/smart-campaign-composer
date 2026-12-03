package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/db"
)

// InsightSource says what asked for a summary: the end of the measurement window,
// or the marketer.
type InsightSource string

const (
	FromWindow InsightSource = "window"
	FromUser   InsightSource = "manual"
)

// Recommendation is one thing Claude suggests for the next campaign.
type Recommendation struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Area   string `json:"area"`
}

type CampaignInsight struct {
	ID              int64                     `json:"id"`
	CampaignID      int64                     `json:"campaign_id"`
	Summary         string                    `json:"summary"`
	Highlights      db.JSON[[]string]         `json:"highlights"`
	Recommendations db.JSON[[]Recommendation] `json:"recommendations"`
	// Metrics are the figures the summary was written from.
	Metrics   db.JSON[json.RawMessage] `json:"metrics"`
	Source    InsightSource            `json:"source"`
	CreatedAt time.Time                `json:"created_at"`
	UpdatedAt time.Time                `json:"updated_at"`

	Campaign *Campaign `json:"campaign,omitzero" model:"belongs_to"`
}
