package segment_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"app/models"
	"app/segment"
)

var catalog = segment.NewCatalog([]string{"Ankara", "İstanbul", "İzmir"})

func definition(change func(*segment.Definition)) segment.Definition {
	def := segment.Definition{
		Version:  segment.Version,
		Channels: []models.Channel{models.SMS},
		Match:    segment.All,
		Conditions: []segment.Condition{
			{Field: "city", Operator: segment.In, Value: json.RawMessage(`["İstanbul","Ankara"]`)},
		},
		Events:  []segment.EventCondition{},
		Exclude: segment.Exclude{NoConsent: true, FreqCapDays: 7},
	}
	if change != nil {
		change(&def)
	}

	return def
}

func condition(field string, op segment.Operator, value string) segment.Condition {
	return segment.Condition{Field: field, Operator: op, Value: json.RawMessage(value)}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		name string
		def  segment.Definition
		want string
	}{
		{"a valid definition", definition(nil), ""},
		{"no channel", definition(func(d *segment.Definition) { d.Channels = nil }), "channels must list"},
		{"an unknown channel", definition(func(d *segment.Definition) { d.Channels = []models.Channel{"push"} }), `"push" is not a channel`},
		{"a repeated channel", definition(func(d *segment.Definition) { d.Channels = []models.Channel{models.SMS, models.SMS} }), "twice"},
		{"no rules", definition(func(d *segment.Definition) { d.Conditions = nil }), "at least one condition or event"},
		{"consent turned off", definition(func(d *segment.Definition) { d.Exclude.NoConsent = false }), "no_consent must be true"},
		{"a long frequency cap", definition(func(d *segment.Definition) { d.Exclude.FreqCapDays = 120 }), "freq_cap_days"},
		{"an unknown field", definition(func(d *segment.Definition) {
			d.Conditions = []segment.Condition{condition("city; drop table customers", segment.Eq, `"x"`)}
		}), `unknown field "city; drop table customers"`},
		{"an operator the type lacks", definition(func(d *segment.Definition) {
			d.Conditions = []segment.Condition{condition("age", segment.In, `[30]`)}
		}), `operator "in" is not allowed`},
		{"a text for a number", definition(func(d *segment.Definition) {
			d.Conditions = []segment.Condition{condition("total_spent", segment.Gt, `"2000"`)}
		}), "value must be a number"},
		{"a reversed between", definition(func(d *segment.Definition) {
			d.Conditions = []segment.Condition{condition("age", segment.Between, `[40, 20]`)}
		}), "lower number first"},
		{"a city without Turkish letters", definition(func(d *segment.Definition) {
			d.Conditions = []segment.Condition{condition("city", segment.Eq, `"Istanbul"`)}
		}), `"Istanbul" is not one of`},
		{"a boolean", definition(func(d *segment.Definition) {
			d.Conditions = []segment.Condition{condition("has_ordered", segment.Is, `false`)}
		}), ""},
		{"an unknown event", definition(func(d *segment.Definition) {
			d.Events = []segment.EventCondition{{EventType: "refund", Did: true, WithinDays: 30, MinCount: 1}}
		}), `unknown event_type "refund"`},
		{"a window over a year", definition(func(d *segment.Definition) {
			d.Events = []segment.EventCondition{{EventType: "purchase", Did: true, WithinDays: 400, MinCount: 1}}
		}), "within_days"},
		{"a count on did false", definition(func(d *segment.Definition) {
			d.Events = []segment.EventCondition{{EventType: "purchase", Did: false, WithinDays: 30, MinCount: 3}}
		}), "min_count must be 1 when did is false"},
		{"a property the event lacks", definition(func(d *segment.Definition) {
			d.Events = []segment.EventCondition{{EventType: "session_start", Did: true, WithinDays: 30, MinCount: 1,
				Filters: []segment.Condition{condition("amount", segment.Gt, `100`)}}}
		}), `session_start events have no "amount" property`},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			problems := strings.Join(segment.Validate(c.def, catalog), "; ")
			if c.want == "" && problems != "" {
				t.Errorf("problems = %q, want none", problems)
			}
			if c.want != "" && !strings.Contains(problems, c.want) {
				t.Errorf("problems = %q, want one mentioning %q", problems, c.want)
			}
		})
	}
}

func TestCompileBindsEveryValue(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	def := definition(func(d *segment.Definition) {
		d.Match = segment.Any
		d.Conditions = append(d.Conditions, condition("age", segment.Between, `[25, 40]`))
		d.Events = []segment.EventCondition{{
			EventType: "product_view", Did: true, WithinDays: 60, MinCount: 3,
			Filters: []segment.Condition{condition("category", segment.Eq, `"kozmetik"`)},
		}}
	})

	compiled, err := segment.Compile(def, catalog, now)
	if err != nil {
		t.Fatal(err)
	}

	where := compiled.Where
	for _, fragment := range []string{"s.city = any(?)", "s.age between ? and ?", ") or (", "(select count(*) from customer_events e", ") >= ?"} {
		if !strings.Contains(where.SQL, fragment) {
			t.Errorf("SQL %q lacks %q", where.SQL, fragment)
		}
	}
	for _, value := range []string{"İstanbul", "kozmetik", "product_view"} {
		if strings.Contains(where.SQL, value) {
			t.Errorf("SQL %q contains the value %q instead of binding it", where.SQL, value)
		}
	}

	want := []any{[]string{"İstanbul", "Ankara"}, 25.0, 40.0, "product_view", now.AddDate(0, 0, -60), "kozmetik", 3}
	if got, _ := json.Marshal(where.Args); string(got) != string(mustJSON(t, want)) {
		t.Errorf("args = %s, want %s", got, mustJSON(t, want))
	}
	if strings.Count(where.SQL, "?") != 7 {
		t.Errorf("SQL has %d placeholders, want 7", strings.Count(where.SQL, "?"))
	}
}

func TestCompileRejectsAnInvalidDefinition(t *testing.T) {
	_, err := segment.Compile(definition(func(d *segment.Definition) { d.Exclude.NoConsent = false }), catalog, time.Now())

	if err == nil || !strings.Contains(err.Error(), "no_consent") {
		t.Errorf("err = %v, want the validation problem", err)
	}
}

func TestParseRejectsUnknownKeys(t *testing.T) {
	_, err := segment.Parse([]byte(`{"version":1,"channels":["sms"],"match":"all","sql":"select 1"}`))

	if err == nil || !strings.Contains(err.Error(), `unknown field "sql"`) {
		t.Errorf("err = %v, want an unknown field error", err)
	}
}

func TestTheSchemaRequiresEveryField(t *testing.T) {
	required := segment.Schema["required"].([]any)
	properties := segment.Schema["properties"].(map[string]any)

	if len(required) != len(properties) {
		t.Errorf("schema requires %d of %d fields; structured outputs need every field required", len(required), len(properties))
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}

	return b
}
