package models

import (
	"time"

	"go.laravel.com/db"
)

type BrandTheme struct {
	ID        int64                      `json:"id"`
	Name      string                     `json:"name"`
	HTML      string                     `json:"html" db:"html"`
	CSS       string                     `json:"css" db:"css"`
	Variables db.JSON[map[string]string] `json:"variables"`
	IsDefault bool                       `json:"is_default" db:",default"`
	CreatedAt time.Time                  `json:"created_at"`
	UpdatedAt time.Time                  `json:"updated_at"`

	Revisions []ThemeRevision `json:"revisions,omitzero" model:"has_many"`
}
