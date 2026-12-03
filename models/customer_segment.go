package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// CustomerSegment is a read-only row of the v_customer_segment view.
type CustomerSegment struct {
	ID                 int64           `json:"customer_id" db:"customer_id"`
	ExternalID         string          `json:"external_id"`
	FirstName          string          `json:"first_name"`
	LastName           string          `json:"last_name"`
	Email              *string         `json:"email"`
	Phone              *string         `json:"phone"`
	Gender             Gender          `json:"gender"`
	BirthDate          *date.Date      `json:"birth_date"`
	Age                *int64          `json:"age"`
	City               *string         `json:"city"`
	Language           string          `json:"language"`
	CreatedAt          time.Time       `json:"created_at"`
	TotalOrders        int64           `json:"total_orders"`
	TotalSpent         numeric.Decimal `json:"total_spent"`
	AvgOrderValue      numeric.Decimal `json:"avg_order_value"`
	LastOrderAt        *time.Time      `json:"last_order_at"`
	LastSeenAt         *time.Time      `json:"last_seen_at"`
	DaysSinceLastOrder *int64          `json:"days_since_last_order"`
	SMSOptIn           bool            `json:"sms_opt_in" db:"sms_opt_in"`
	EmailOptIn         bool            `json:"email_opt_in"`
	LastSMSAt          *time.Time      `json:"last_sms_at" db:"last_sms_at"`
	LastEmailAt        *time.Time      `json:"last_email_at"`
	SMSSuppressed      bool            `json:"sms_suppressed" db:"sms_suppressed"`
	EmailSuppressed    bool            `json:"email_suppressed"`
}

func (CustomerSegment) TableName() string {
	return "v_customer_segment"
}
