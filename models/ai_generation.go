package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

type GenerationStep string

const (
	StepPlan    GenerationStep = "plan"
	StepSegment GenerationStep = "segment"
	StepContent GenerationStep = "content"
	StepTheme   GenerationStep = "theme"
	StepSummary GenerationStep = "summary"
)

type GenerationStatus string

const (
	GenerationSucceeded GenerationStatus = "succeeded"
	GenerationInvalid   GenerationStatus = "invalid"
	GenerationFailed    GenerationStatus = "failed"
)

// AIGeneration records one Claude call: prompt version, tokens, cost and outcome.
// Attempt counts the schema-correction retries (1 is the first call).
type AIGeneration struct {
	ID               int64                    `json:"id"`
	CampaignID       *int64                   `json:"campaign_id"`
	Step             GenerationStep           `json:"step"`
	Attempt          int64                    `json:"attempt" db:",default"`
	PromptVersion    string                   `json:"prompt_version"`
	Model            string                   `json:"model"`
	Request          db.JSON[map[string]any]  `json:"request"`
	Response         *db.JSON[map[string]any] `json:"response"`
	InputTokens      int64                    `json:"input_tokens" db:",default"`
	OutputTokens     int64                    `json:"output_tokens" db:",default"`
	CacheReadTokens  int64                    `json:"cache_read_tokens" db:",default"`
	CacheWriteTokens int64                    `json:"cache_write_tokens" db:",default"`
	CostUSD          numeric.Decimal          `json:"cost_usd" db:"cost_usd,default"`
	LatencyMS        *int64                   `json:"latency_ms" db:"latency_ms"`
	Status           GenerationStatus         `json:"status"`
	Error            *string                  `json:"error"`
	CreatedAt        time.Time                `json:"created_at"`
	UpdatedAt        time.Time                `json:"updated_at"`

	Campaign *Campaign `json:"campaign,omitzero" model:"belongs_to"`
}

func (AIGeneration) TableName() string {
	return "ai_generations"
}
