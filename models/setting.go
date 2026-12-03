package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/db"
)

// Setting is one key of application settings that the panel can change at runtime.
type Setting struct {
	ID        string                   `json:"key" db:"key"`
	Value     db.JSON[json.RawMessage] `json:"value"`
	CreatedAt time.Time                `json:"created_at"`
	UpdatedAt time.Time                `json:"updated_at"`
}
