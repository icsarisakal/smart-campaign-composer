package models

import (
	"encoding/json"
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

// Stage is where the campaign's workflow is, for the review screen. Status stays the
// business state of design.md: draft, scheduled, sent or cancelled.
type Stage string

const (
	StageGenerating  Stage = "generating"
	StageClarifying  Stage = "clarifying"
	StageReview      Stage = "review"
	StageScheduled   Stage = "scheduled"
	StageReadyToSend Stage = "ready_to_send"
	StageSending     Stage = "sending"
	StageSent        Stage = "sent"
	StageSummarizing Stage = "summarizing"
	StageFailed      Stage = "failed"
	StageCancelled   Stage = "cancelled"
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
	SendBatchID      *string                  `json:"send_batch_id"`
	LastError        *string                  `json:"last_error"`
	Stage            Stage                    `json:"stage" db:",default"`
	PlanApproval     Approval                 `json:"plan_approval" db:",default"`
	PlanVersion      int64                    `json:"plan_version" db:",default"`
	SegmentApproval  Approval                 `json:"segment_approval" db:",default"`
	SegmentStale     bool                     `json:"segment_stale" db:",default"`
	Clarifications   db.JSON[json.RawMessage] `json:"clarifications" db:",default"`
	CreatedAt        time.Time                `json:"created_at"`
	UpdatedAt        time.Time                `json:"updated_at"`

	Segment    *Segment          `json:"segment,omitzero" model:"belongs_to"`
	BrandTheme *BrandTheme       `json:"brand_theme,omitzero" model:"belongs_to"`
	Contents   []CampaignContent `json:"contents,omitzero" model:"has_many"`
	Insights   []CampaignInsight `json:"insights,omitzero" model:"has_many"`
	Stats      *CampaignStat     `json:"stats,omitzero" model:"has_one,foreign_key=campaign_id"`
}
