package models

import "time"

type MessageStatus string

const (
	MessageQueued    MessageStatus = "queued"
	MessageSent      MessageStatus = "sent"
	MessageDelivered MessageStatus = "delivered"
	MessageFailed    MessageStatus = "failed"
	// MessageSkipped is a message dropped at send time: consent withdrawn, the
	// address suppressed, the frequency cap reached or the campaign cancelled.
	MessageSkipped MessageStatus = "skipped"
)

type Message struct {
	ID                int64         `json:"id"`
	CampaignID        int64         `json:"campaign_id"`
	CampaignContentID int64         `json:"campaign_content_id"`
	CustomerID        int64         `json:"customer_id"`
	Channel           Channel       `json:"channel"`
	ToAddress         string        `json:"to_address"`
	Status            MessageStatus `json:"status" db:",default"`
	IdempotencyKey    string        `json:"idempotency_key"`
	ProviderMsgID     *string       `json:"provider_msg_id" db:"provider_msg_id"`
	Attempts          int64         `json:"attempts" db:",default"`
	Error             *string       `json:"error"`
	SentAt            *time.Time    `json:"sent_at"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`

	Campaign *Campaign        `json:"campaign,omitzero" model:"belongs_to"`
	Content  *CampaignContent `json:"content,omitzero" model:"belongs_to,foreign_key=campaign_content_id"`
	Customer *Customer        `json:"customer,omitzero" model:"belongs_to"`
	Events   []MessageEvent   `json:"events,omitzero" model:"has_many"`
}
