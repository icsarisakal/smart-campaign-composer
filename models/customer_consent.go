package models

import "time"

type ConsentStatus string

const (
	OptIn  ConsentStatus = "opt_in"
	OptOut ConsentStatus = "opt_out"
)

type ConsentSource string

const (
	FromIYS    ConsentSource = "iys"
	FromForm   ConsentSource = "form"
	FromImport ConsentSource = "import"
)

type CustomerConsent struct {
	ID         int64         `json:"id"`
	CustomerID int64         `json:"customer_id"`
	Channel    Channel       `json:"channel"`
	Status     ConsentStatus `json:"status"`
	Source     ConsentSource `json:"source"`
	IYSRef     *string       `json:"iys_ref" db:"iys_ref"`
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`

	Customer *Customer `json:"customer,omitzero" model:"belongs_to"`
}
