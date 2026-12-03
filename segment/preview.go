package segment

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	sampleSize        = 10
	smallAudience     = 50
	statementTimeout  = "5s"
	noConsentShareCap = 0.4
)

// Preview is SegmentPreviewDTO. The three groups partition the matched customers:
// Reachable on at least one channel, excluded for lack of consent or an address on
// every channel, or excluded by the frequency cap on every channel they consented to.
// Per-channel counts are nil for channels the definition does not use.
type Preview struct {
	TotalMatched      int64            `json:"total_matched"`
	Reachable         int64            `json:"reachable"`
	ReachableSMS      *int64           `json:"reachable_sms"`
	ReachableEmail    *int64           `json:"reachable_email"`
	ExcludedNoConsent int64            `json:"excluded_no_consent"`
	ExcludedFreqCap   int64            `json:"excluded_freq_cap"`
	Sample            []SampleCustomer `json:"sample"`
	Warnings          []string         `json:"warnings"`
}

// SampleCustomer shows a reachable customer without contact details: the first name
// and the initial of the last name only.
type SampleCustomer struct {
	CustomerID         int64            `json:"customer_id"`
	Name               string           `json:"name"`
	City               *string          `json:"city"`
	Age                *int64           `json:"age"`
	TotalOrders        int64            `json:"total_orders"`
	TotalSpent         string           `json:"total_spent"`
	DaysSinceLastOrder *int64           `json:"days_since_last_order"`
	Channels           []models.Channel `json:"channels"`
}

// Run previews def: it counts the audience and picks a sample. Queries stop after a
// few seconds, so an expensive definition fails instead of loading the database.
func Run(ctx context.Context, catalog Catalog, def Definition) (Preview, error) {
	compiled, err := Compile(def, catalog, date.Now(ctx))
	if err != nil {
		return Preview{}, err
	}

	var preview Preview
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "set local statement_timeout = '"+statementTimeout+"'"); err != nil {
			return err
		}

		if preview, err = counts(ctx, compiled); err != nil {
			return err
		}
		if preview.Sample, err = sample(ctx, compiled); err != nil {
			return err
		}

		customers, err := db.SelectOne[int64](ctx, "select count(*) from customers")
		if err != nil {
			return err
		}
		preview.Warnings = warnings(preview, customers)

		return nil
	})

	return preview, err
}

// Refresh previews a stored segment and records its reachable size.
func Refresh(ctx context.Context, s *models.Segment) (Preview, error) {
	raw, err := json.Marshal(s.Definition.V)
	if err != nil {
		return Preview{}, err
	}
	def, err := Parse(raw)
	if err != nil {
		return Preview{}, err
	}
	catalog, err := Load(ctx)
	if err != nil {
		return Preview{}, err
	}

	preview, err := Run(ctx, catalog, def)
	if err != nil {
		return Preview{}, err
	}

	err = model.Update(ctx, s, db.Values{"estimated_size": preview.Reachable, "computed_at": date.Now(ctx)})

	return preview, err
}

// FirstNames returns the distinct first names of the customers reachable on ch, for
// sizing personalised messages.
func FirstNames(ctx context.Context, catalog Catalog, def Definition, ch models.Channel) ([]string, error) {
	compiled, err := Compile(def, catalog, date.Now(ctx))
	if err != nil {
		return nil, err
	}
	if !slices.Contains(compiled.Channels, ch) {
		return nil, nil
	}

	where := join([]Query{compiled.Where, compiled.Reachable(ch)}, " and ")

	return db.Select[string](ctx, "select distinct s.first_name from v_customer_segment s where "+where.SQL, where.Args...)
}

func counts(ctx context.Context, c Compiled) (Preview, error) {
	consentAny := anyOf(c, func(ch models.Channel) Query { return c.consent[ch] })
	reachableAny := anyOf(c, c.Reachable)

	selects := []Query{
		{SQL: "count(*) as total_matched"},
		filtered("reachable", reachableAny),
		filtered("reachable_sms", channelOrFalse(c, models.SMS)),
		filtered("reachable_email", channelOrFalse(c, models.Email)),
		filtered("excluded_no_consent", Query{SQL: "not " + consentAny.SQL, Args: consentAny.Args}),
		filtered("excluded_freq_cap", join([]Query{consentAny, {SQL: "not " + reachableAny.SQL, Args: reachableAny.Args}}, " and ")),
	}

	query := list(selects)
	type row struct {
		TotalMatched      int64
		Reachable         int64
		ReachableSMS      int64 `db:"reachable_sms"`
		ReachableEmail    int64
		ExcludedNoConsent int64
		ExcludedFreqCap   int64
	}
	r, err := db.SelectOne[row](ctx,
		"select "+query.SQL+" from v_customer_segment s where "+c.Where.SQL,
		append(query.Args, c.Where.Args...)...)
	if err != nil {
		return Preview{}, err
	}

	preview := Preview{
		TotalMatched:      r.TotalMatched,
		Reachable:         r.Reachable,
		ExcludedNoConsent: r.ExcludedNoConsent,
		ExcludedFreqCap:   r.ExcludedFreqCap,
	}
	if slices.Contains(c.Channels, models.SMS) {
		preview.ReachableSMS = new(r.ReachableSMS)
	}
	if slices.Contains(c.Channels, models.Email) {
		preview.ReachableEmail = new(r.ReachableEmail)
	}

	return preview, nil
}

func sample(ctx context.Context, c Compiled) ([]SampleCustomer, error) {
	reachableAny := anyOf(c, c.Reachable)
	sms := channelOrFalse(c, models.SMS)
	email := channelOrFalse(c, models.Email)

	type row struct {
		CustomerID         int64
		FirstName          string
		LastName           string
		City               *string
		Age                *int64
		TotalOrders        int64
		TotalSpent         string
		DaysSinceLastOrder *int64
		SMS                bool `db:"sms"`
		Email              bool
	}

	where := join([]Query{c.Where, reachableAny}, " and ")
	args := append(append(append([]any{}, sms.Args...), email.Args...), where.Args...)
	rows, err := db.Select[row](ctx, fmt.Sprintf(`select s.customer_id, s.first_name, s.last_name, s.city, s.age,
			s.total_orders, s.total_spent::text as total_spent, s.days_since_last_order,
			(%s) as sms, (%s) as email
		from v_customer_segment s where %s order by s.customer_id limit %d`, sms.SQL, email.SQL, where.SQL, sampleSize),
		args...)
	if err != nil {
		return nil, err
	}

	customers := make([]SampleCustomer, 0, len(rows))
	for _, r := range rows {
		var channels []models.Channel
		if r.SMS {
			channels = append(channels, models.SMS)
		}
		if r.Email {
			channels = append(channels, models.Email)
		}
		customers = append(customers, SampleCustomer{
			CustomerID: r.CustomerID, Name: shortName(r.FirstName, r.LastName), City: r.City, Age: r.Age,
			TotalOrders: r.TotalOrders, TotalSpent: r.TotalSpent, DaysSinceLastOrder: r.DaysSinceLastOrder,
			Channels: channels,
		})
	}

	return customers, nil
}

func warnings(p Preview, customers int64) []string {
	var out []string
	switch {
	case p.TotalMatched == 0:
		return append(out, "Hiçbir müşteri eşleşmedi; koşulları gevşetmeyi deneyin.")
	case p.Reachable == 0:
		out = append(out, "Eşleşen müşterilerin hiçbirine ulaşılamıyor: izin, adres ya da frekans sınırı hepsini eliyor.")
	case p.Reachable < smallAudience:
		out = append(out, fmt.Sprintf("Ulaşılabilir kitle çok küçük: %d kişi.", p.Reachable))
	}

	if share := float64(p.ExcludedNoConsent) / float64(p.TotalMatched); share > noConsentShareCap {
		out = append(out, fmt.Sprintf("Eşleşenlerden %d kişi (%%%.0f) seçilen kanallarda izinsiz ya da adressiz.", p.ExcludedNoConsent, share*100))
	}
	if customers > 0 && p.TotalMatched*2 > customers {
		out = append(out, "Segment müşterilerin yarısından fazlasını kapsıyor; hedefleme gerçekten bu kadar geniş mi?")
	}

	return out
}

func anyOf(c Compiled, query func(models.Channel) Query) Query {
	parts := make([]Query, 0, len(c.Channels))
	for _, ch := range c.Channels {
		parts = append(parts, query(ch))
	}

	return join(parts, " or ")
}

func channelOrFalse(c Compiled, ch models.Channel) Query {
	if !slices.Contains(c.Channels, ch) {
		return Query{SQL: "false"}
	}

	return c.Reachable(ch)
}

func filtered(name string, condition Query) Query {
	return Query{SQL: "count(*) filter (where " + condition.SQL + ") as " + name, Args: condition.Args}
}

func list(parts []Query) Query {
	q := Query{}
	for i, p := range parts {
		if i > 0 {
			q.SQL += ", "
		}
		q.SQL += p.SQL
		q.Args = append(q.Args, p.Args...)
	}

	return q
}

func shortName(first, last string) string {
	initial, _ := utf8.DecodeRuneInString(last)
	if initial == utf8.RuneError {
		return first
	}

	return first + " " + string(initial) + "."
}
