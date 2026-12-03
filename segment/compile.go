package segment

import (
	"fmt"
	"strings"
	"time"

	"app/models"
)

// Query is a SQL fragment with ? placeholders and the values they bind, in order.
type Query struct {
	SQL  string
	Args []any
}

// Compiled is a validated definition turned into SQL over v_customer_segment, aliased s.
// Where selects the customers the conditions match. Consent and Fresh say, per channel,
// who may be messaged and who is outside the frequency cap; the preview counts them
// and the sender filters on them.
type Compiled struct {
	Where    Query
	Channels []models.Channel
	consent  map[models.Channel]Query
	fresh    map[models.Channel]Query
}

// Compile turns def into SQL. now anchors event windows and the frequency cap, so a
// test can move the clock. def must be valid for catalog.
func Compile(def Definition, catalog Catalog, now time.Time) (Compiled, error) {
	if problems := Validate(def, catalog); len(problems) > 0 {
		return Compiled{}, &InvalidError{Problems: problems}
	}

	var parts []Query
	for _, c := range def.Conditions {
		f, _ := find(catalog.Fields, c.Field)
		value, _ := decodeValue(f, c)
		parts = append(parts, comparison(f.sql, c.Operator, value))
	}
	for _, e := range def.Events {
		spec, _ := catalog.event(e.EventType)
		parts = append(parts, eventCondition(spec, e, now))
	}

	joiner := " and "
	if def.Match == Any {
		joiner = " or "
	}

	compiled := Compiled{
		Where:    join(parts, joiner),
		Channels: def.Channels,
		consent:  map[models.Channel]Query{},
		fresh:    map[models.Channel]Query{},
	}
	for _, ch := range def.Channels {
		compiled.consent[ch] = consentFor(ch)
		compiled.fresh[ch] = freshFor(ch, def.Exclude.FreqCapDays, now)
	}

	return compiled, nil
}

// Reachable is who may be messaged on ch: consent, an address and outside the cap.
func (c Compiled) Reachable(ch models.Channel) Query {
	return join([]Query{c.consent[ch], c.fresh[ch]}, " and ")
}

// Recipients selects the matched customers who are reachable on ch.
func (c Compiled) Recipients(ch models.Channel) Query {
	return join([]Query{c.Where, c.Reachable(ch)}, " and ")
}

// InvalidError lists why a definition cannot be compiled.
type InvalidError struct {
	Problems []string
}

func (e *InvalidError) Error() string {
	return "invalid segment definition: " + strings.Join(e.Problems, "; ")
}

func comparison(sql string, op Operator, value any) Query {
	switch op {
	case Eq, Is:
		return Query{SQL: sql + " = ?", Args: []any{value}}
	case Neq:
		return Query{SQL: sql + " <> ?", Args: []any{value}}
	case Gt:
		return Query{SQL: sql + " > ?", Args: []any{value}}
	case Gte:
		return Query{SQL: sql + " >= ?", Args: []any{value}}
	case Lt:
		return Query{SQL: sql + " < ?", Args: []any{value}}
	case Lte:
		return Query{SQL: sql + " <= ?", Args: []any{value}}
	case Between:
		pair := value.([]float64)
		return Query{SQL: sql + " between ? and ?", Args: []any{pair[0], pair[1]}}
	case In:
		return Query{SQL: sql + " = any(?)", Args: []any{value}}
	case NotIn:
		return Query{SQL: sql + " <> all(?)", Args: []any{value}}
	}

	panic(fmt.Sprintf("segment: operator %q passed validation without SQL", op))
}

func eventCondition(spec EventSpec, e EventCondition, now time.Time) Query {
	parts := []Query{
		{SQL: "e.customer_id = s.customer_id"},
		{SQL: "e.event_type = ?", Args: []any{e.EventType}},
		{SQL: "e.occurred_at >= ?", Args: []any{now.AddDate(0, 0, -e.WithinDays)}},
	}
	for _, filter := range e.Filters {
		f, _ := find(spec.Filters, filter.Field)
		value, _ := decodeValue(f, filter)
		parts = append(parts, comparison(f.sql, filter.Operator, value))
	}
	where := join(parts, " and ")

	switch {
	case !e.Did:
		return Query{SQL: "not exists (select 1 from customer_events e where " + where.SQL + ")", Args: where.Args}
	case e.MinCount <= 1:
		return Query{SQL: "exists (select 1 from customer_events e where " + where.SQL + ")", Args: where.Args}
	default:
		return Query{
			SQL:  "(select count(*) from customer_events e where " + where.SQL + ") >= ?",
			Args: append(where.Args, e.MinCount),
		}
	}
}

func consentFor(ch models.Channel) Query {
	if ch == models.SMS {
		return Query{SQL: "(s.sms_opt_in and s.phone is not null and not s.sms_suppressed)"}
	}

	return Query{SQL: "(s.email_opt_in and s.email is not null and not s.email_suppressed)"}
}

func freshFor(ch models.Channel, capDays int, now time.Time) Query {
	if capDays == 0 {
		return Query{SQL: "true"}
	}

	column := "s.last_email_at"
	if ch == models.SMS {
		column = "s.last_sms_at"
	}

	return Query{SQL: "(" + column + " is null or " + column + " < ?)", Args: []any{now.AddDate(0, 0, -capDays)}}
}

func join(parts []Query, joiner string) Query {
	if len(parts) == 0 {
		return Query{SQL: "true"}
	}

	sqls := make([]string, 0, len(parts))
	var args []any
	for _, p := range parts {
		sqls = append(sqls, "("+p.SQL+")")
		args = append(args, p.Args...)
	}

	return Query{SQL: "(" + strings.Join(sqls, joiner) + ")", Args: args}
}
