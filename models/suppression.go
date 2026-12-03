package models

import "time"

type SuppressionReason string

const (
	SuppressedBounce    SuppressionReason = "bounce"
	SuppressedComplaint SuppressionReason = "complaint"
	SuppressedManually  SuppressionReason = "manual"
)

// Suppression is an address that is never messaged on its channel again, whatever
// the customer's consent says.
type Suppression struct {
	ID        int64             `json:"id"`
	Channel   Channel           `json:"channel"`
	Address   string            `json:"address"`
	Reason    SuppressionReason `json:"reason"`
	CreatedAt time.Time         `json:"created_at"`
}
