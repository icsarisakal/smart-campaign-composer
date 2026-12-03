// Package segment turns a segment definition, a JSON DSL that Claude or a marketer
// writes, into a parameterised query over v_customer_segment and previews its audience.
// Claude never writes SQL: every column comes from the catalog, every value is bound.
package segment

import (
	"bytes"
	"encoding/json"

	"app/models"
)

const Version = 1

type Match string

const (
	All Match = "all"
	Any Match = "any"
)

type Operator string

const (
	Eq      Operator = "eq"
	Neq     Operator = "neq"
	Gt      Operator = "gt"
	Gte     Operator = "gte"
	Lt      Operator = "lt"
	Lte     Operator = "lte"
	Between Operator = "between"
	In      Operator = "in"
	NotIn   Operator = "not_in"
	Is      Operator = "is"
)

// Definition is SegmentDefinitionDTO, stored in segments.definition. Channels lists
// every channel the campaign uses; consent and frequency caps apply per channel.
type Definition struct {
	Version    int              `json:"version"`
	Channels   []models.Channel `json:"channels"`
	Match      Match            `json:"match"`
	Conditions []Condition      `json:"conditions"`
	Events     []EventCondition `json:"events"`
	Exclude    Exclude          `json:"exclude"`
}

// Condition is ConditionDTO. Value is decoded by the field's type: a number, two
// numbers for between, a string, a list of strings for in / not_in, or a boolean.
type Condition struct {
	Field    string          `json:"field"`
	Operator Operator        `json:"operator"`
	Value    json.RawMessage `json:"value"`
}

// EventCondition is EventConditionDTO: the customer did (or did not) do EventType at
// least MinCount times in the last WithinDays days, counting only events whose
// properties match Filters.
type EventCondition struct {
	EventType  string      `json:"event_type"`
	Did        bool        `json:"did"`
	WithinDays int         `json:"within_days"`
	MinCount   int         `json:"min_count"`
	Filters    []Condition `json:"filters"`
}

// Exclude removes customers without consent and an address on a channel, and those
// messaged on it in the last FreqCapDays days. Consent is required by law (İYS), so
// NoConsent must stay true.
type Exclude struct {
	NoConsent   bool `json:"no_consent"`
	FreqCapDays int  `json:"freq_cap_days"`
}

// Parse decodes a definition from JSON, rejecting unknown keys.
func Parse(raw []byte) (Definition, error) {
	var def Definition
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&def); err != nil {
		return Definition{}, err
	}

	return def, nil
}
