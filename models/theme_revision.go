package models

import "time"

type RevisionSource string

const (
	FromChat   RevisionSource = "chat"
	FromManual RevisionSource = "manual"
)

type ThemeRevision struct {
	ID           int64          `json:"id"`
	BrandThemeID int64          `json:"brand_theme_id"`
	HTML         string         `json:"html" db:"html"`
	CSS          string         `json:"css" db:"css"`
	Source       RevisionSource `json:"source"`
	ChatPrompt   *string        `json:"chat_prompt"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`

	BrandTheme *BrandTheme `json:"brand_theme,omitzero" model:"belongs_to"`
}
