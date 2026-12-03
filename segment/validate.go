package segment

import (
	"encoding/json"
	"fmt"
	"slices"

	"app/models"
)

const (
	maxConditions  = 20
	maxEvents      = 10
	maxWithinDays  = 365
	maxFreqCapDays = 90
)

// Validate checks a definition against the catalog. The problems are written for
// whoever has to fix them: Claude in the correction loop, or a marketer editing JSON.
func Validate(def Definition, catalog Catalog) []string {
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }

	if def.Version != Version {
		add("version must be %d", Version)
	}
	if len(def.Channels) == 0 {
		add("channels must list sms, email or both")
	}
	for i, ch := range def.Channels {
		if ch != models.SMS && ch != models.Email {
			add("channels[%d] %q is not a channel; use sms or email", i, ch)
		}
		if slices.Index(def.Channels, ch) != i {
			add("channels lists %q twice", ch)
		}
	}
	if def.Match != All && def.Match != Any {
		add(`match must be "all" or "any"`)
	}
	if len(def.Conditions) == 0 && len(def.Events) == 0 {
		add("add at least one condition or event; a segment of every customer is not allowed")
	}
	if len(def.Conditions) > maxConditions {
		add("use at most %d conditions", maxConditions)
	}
	if len(def.Events) > maxEvents {
		add("use at most %d event conditions", maxEvents)
	}
	if !def.Exclude.NoConsent {
		add("exclude.no_consent must be true: messages go only to customers who opted in")
	}
	if def.Exclude.FreqCapDays < 0 || def.Exclude.FreqCapDays > maxFreqCapDays {
		add("exclude.freq_cap_days must be between 0 and %d", maxFreqCapDays)
	}

	for i, c := range def.Conditions {
		path := fmt.Sprintf("conditions[%d]", i)
		f, ok := find(catalog.Fields, c.Field)
		if !ok {
			add("%s: unknown field %q", path, c.Field)
			continue
		}
		if _, problem := decodeValue(f, c); problem != "" {
			add("%s (%s): %s", path, c.Field, problem)
		}
	}

	for i, e := range def.Events {
		path := fmt.Sprintf("events[%d]", i)
		spec, ok := catalog.event(e.EventType)
		if !ok {
			add("%s: unknown event_type %q", path, e.EventType)
			continue
		}
		if e.WithinDays < 1 || e.WithinDays > maxWithinDays {
			add("%s: within_days must be between 1 and %d", path, maxWithinDays)
		}
		if e.MinCount < 1 {
			add("%s: min_count must be at least 1", path)
		}
		if !e.Did && e.MinCount != 1 {
			add(`%s: min_count must be 1 when did is false ("never did it")`, path)
		}
		for j, filter := range e.Filters {
			f, ok := find(spec.Filters, filter.Field)
			if !ok {
				add("%s.filters[%d]: %s events have no %q property", path, j, e.EventType, filter.Field)
				continue
			}
			if _, problem := decodeValue(f, filter); problem != "" {
				add("%s.filters[%d] (%s): %s", path, j, filter.Field, problem)
			}
		}
	}

	return problems
}

// decodeValue returns the condition's value in the Go shape its operator needs, or
// a problem describing why it can't.
func decodeValue(f Field, c Condition) (any, string) {
	if !slices.Contains(f.Operators, c.Operator) {
		return nil, fmt.Sprintf("operator %q is not allowed; use one of %v", c.Operator, f.Operators)
	}

	switch {
	case c.Operator == Between:
		var pair []float64
		if json.Unmarshal(c.Value, &pair) != nil || len(pair) != 2 {
			return nil, "between needs a list of two numbers [low, high]"
		}
		if pair[0] > pair[1] {
			return nil, "between needs the lower number first"
		}
		return pair, ""

	case f.Type == Number:
		var n float64
		if json.Unmarshal(c.Value, &n) != nil {
			return nil, "value must be a number"
		}
		return n, ""

	case f.Type == Boolean:
		var b bool
		if json.Unmarshal(c.Value, &b) != nil {
			return nil, "value must be true or false"
		}
		return b, ""

	case c.Operator == In || c.Operator == NotIn:
		var values []string
		if json.Unmarshal(c.Value, &values) != nil || len(values) == 0 {
			return nil, "value must be a non-empty list of strings"
		}
		for _, v := range values {
			if !slices.Contains(f.EnumValues, v) {
				return nil, fmt.Sprintf("%q is not one of %v", v, f.EnumValues)
			}
		}
		return values, ""

	default:
		var s string
		if json.Unmarshal(c.Value, &s) != nil {
			return nil, "value must be a string"
		}
		if !slices.Contains(f.EnumValues, s) {
			return nil, fmt.Sprintf("%q is not one of %v", s, f.EnumValues)
		}
		return s, ""
	}
}
