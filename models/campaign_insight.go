package models

import (
	"time"

	"go.laravel.com/db"
)

type CampaignInsight struct {
	ID              int64                     `json:"id"`
	CampaignID      int64                     `json:"campaign_id"`
	Summary         string                    `json:"summary"`
	Recommendations db.JSON[[]map[string]any] `json:"recommendations"`
	CreatedAt       time.Time                 `json:"created_at"`
	UpdatedAt       time.Time                 `json:"updated_at"`

	Campaign *Campaign `json:"campaign,omitzero" model:"belongs_to"`
}
