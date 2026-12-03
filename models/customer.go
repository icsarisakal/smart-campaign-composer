package models

import (
	"time"

	"go.laravel.com/date"
)

type Gender string

const (
	Female      Gender = "female"
	Male        Gender = "male"
	Unspecified Gender = "unspecified"
)

type Customer struct {
	ID         int64      `json:"id"`
	ExternalID string     `json:"external_id"`
	FirstName  string     `json:"first_name"`
	LastName   string     `json:"last_name"`
	Email      *string    `json:"email"`
	Phone      *string    `json:"phone"`
	Gender     Gender     `json:"gender" db:",default"`
	BirthDate  *date.Date `json:"birth_date"`
	City       *string    `json:"city"`
	Language   string     `json:"language" db:",default"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Consents []CustomerConsent `json:"consents,omitzero" model:"has_many"`
	Events   []CustomerEvent   `json:"events,omitzero" model:"has_many"`
	Metrics  *CustomerMetric   `json:"metrics,omitzero" model:"has_one,foreign_key=customer_id"`
}
