package models

import (
	"time"

	"go.laravel.com/db"
)

// Segment.Definition holds the segment DSL (SegmentDefinitionDTO); its Go shape comes
// with the segment engine.
type Segment struct {
	ID            int64                   `json:"id"`
	Name          string                  `json:"name"`
	Definition    db.JSON[map[string]any] `json:"definition"`
	EstimatedSize *int64                  `json:"estimated_size"`
	ComputedAt    *time.Time              `json:"computed_at"`
	CreatedAt     time.Time               `json:"created_at"`
	UpdatedAt     time.Time               `json:"updated_at"`
}
