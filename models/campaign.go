package models

import (
	"time"

	"go.laravel.com/db"
)

type CampaignStatus string

const (
	Draft     CampaignStatus = "draft"
	Scheduled CampaignStatus = "scheduled"
	Sent      CampaignStatus = "sent"
	Cancelled CampaignStatus = "cancelled"
)

type Campaign struct {
	ID               int64                    `json:"id"`
	Name             string                   `json:"name"`
	Brief            string                   `json:"brief"`
	Plan             *db.JSON[map[string]any] `json:"plan"`
	Status           CampaignStatus           `json:"status" db:",default"`
	Channels         db.JSON[[]Channel]       `json:"channels"`
	ABTest           bool                     `json:"ab_test" db:"ab_test,default"`
	SegmentID        *int64                   `json:"segment_id"`
	BrandThemeID     *int64                   `json:"brand_theme_id"`
	WorkflowRunID    *string                  `json:"workflow_run_id"`
	ScheduledAt      *time.Time               `json:"scheduled_at"`
	SendingStartedAt *time.Time               `json:"sending_started_at"`
	SentAt           *time.Time               `json:"sent_at"`
	LastError        *string                  `json:"last_error"`
	CreatedAt        time.Time                `json:"created_at"`
	UpdatedAt        time.Time                `json:"updated_at"`

	Segment    *Segment          `json:"segment,omitzero" model:"belongs_to"`
	BrandTheme *BrandTheme       `json:"brand_theme,omitzero" model:"belongs_to"`
	Contents   []CampaignContent `json:"contents,omitzero" model:"has_many"`
	Insights   []CampaignInsight `json:"insights,omitzero" model:"has_many"`
	Stats      *CampaignStat     `json:"stats,omitzero" model:"has_one,foreign_key=campaign_id"`
}
