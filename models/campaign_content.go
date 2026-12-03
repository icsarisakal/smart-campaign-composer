package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/db"
)

type Variant string

const (
	VariantA Variant = "A"
	VariantB Variant = "B"
)

type SMSEncoding string

const (
	GSM7 SMSEncoding = "gsm7"
	UCS2 SMSEncoding = "ucs2"
)

type Approval string

const (
	Pending  Approval = "pending"
	Approved Approval = "approved"
	Rejected Approval = "rejected"
)

type CampaignContent struct {
	ID          int64                     `json:"id"`
	CampaignID  int64                     `json:"campaign_id"`
	Channel     Channel                   `json:"channel"`
	Variant     Variant                   `json:"variant" db:",default"`
	Subject     *string                   `json:"subject"`
	Preheader   *string                   `json:"preheader"`
	BodyText    *string                   `json:"body_text"`
	BodyHTML    *string                   `json:"body_html" db:"body_html"`
	SMSEncoding *SMSEncoding              `json:"sms_encoding" db:"sms_encoding"`
	SMSParts    *int64                    `json:"sms_parts" db:"sms_parts"`
	Approval    Approval                  `json:"approval" db:",default"`
	Version     int64                     `json:"version" db:",default"`
	Blocks      *db.JSON[json.RawMessage] `json:"blocks"`
	Stale       bool                      `json:"stale" db:",default"`
	CreatedAt   time.Time                 `json:"created_at"`
	UpdatedAt   time.Time                 `json:"updated_at"`

	Campaign *Campaign `json:"campaign,omitzero" model:"belongs_to"`
}
