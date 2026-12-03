package models

import (
	"time"

	"go.laravel.com/numeric"
)

// CustomerMetric is keyed by customer_id and written by actions.RefreshCustomerMetrics.
type CustomerMetric struct {
	ID            int64           `json:"customer_id" db:"customer_id"`
	TotalOrders   int64           `json:"total_orders"`
	TotalSpent    numeric.Decimal `json:"total_spent"`
	AvgOrderValue numeric.Decimal `json:"avg_order_value"`
	LastOrderAt   *time.Time      `json:"last_order_at"`
	LastSeenAt    *time.Time      `json:"last_seen_at"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}
