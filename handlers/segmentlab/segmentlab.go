// Package segmentlab is the page for trying segments: describe an audience, let Claude
// write the definition, edit the JSON and preview who it reaches.
package segmentlab

import (
	"encoding/json"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/segment"
	"app/services"
)

// Example is the definition the page starts with: recent cart abandoners on SMS.
var Example = segment.Definition{
	Version:  segment.Version,
	Channels: []models.Channel{models.SMS},
	Match:    segment.All,
	Conditions: []segment.Condition{
		{Field: "has_ordered", Operator: segment.Is, Value: json.RawMessage(`true`)},
	},
	Events: []segment.EventCondition{
		{EventType: "add_to_cart", Did: true, WithinDays: 14, MinCount: 1, Filters: []segment.Condition{}},
		{EventType: "purchase", Did: false, WithinDays: 14, MinCount: 1, Filters: []segment.Condition{}},
	},
	Exclude: segment.Exclude{NoConsent: true, FreqCapDays: 7},
}

func Show(r *web.Request) *web.Response {
	catalog, err := segment.Load(r)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := services.From(r).LLM.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	example, err := json.MarshalIndent(Example, "", "  ")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Segments/Lab", inertia.Props{
		"catalog": catalog,
		"example": string(example),
		"model":   settings.Model.Label(),
	})
}
