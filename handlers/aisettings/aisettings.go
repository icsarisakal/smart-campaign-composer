// Package aisettings is the settings panel for the Claude model and its fallback.
package aisettings

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/llm"
	"app/services"
)

type modelOption struct {
	Value       llm.Model `json:"value"`
	Label       string    `json:"label"`
	Price       string    `json:"price"`
	Description string    `json:"description"`
}

var options = []modelOption{
	{llm.Opus, llm.Opus.Label(), "$4 / $20", "En yetenekli model. Plan ve içerik kalitesi en yüksek, en yavaş ve en pahalı seçenek."},
	{llm.Sonnet, llm.Sonnet.Label(), "$2 / $10", "Hız ile kalite arasında denge. Opus'un yarı fiyatına çoğu kampanyada yeterli."},
	{llm.Haiku, llm.Haiku.Label(), "$0.10 / $0.50", "En hızlı ve en ucuz. Basit isteklerde yeterli, karmaşık brief'lerde daha çok düzeltme gerektirebilir."},
}

type usageRow struct {
	Model string `json:"model"`
	Calls int64  `json:"calls"`
	Cost  string `json:"cost"`
}

func Edit(r *web.Request) *web.Response {
	settings, err := services.From(r).LLM.Settings(r)
	if err != nil {
		return web.Fail(err)
	}

	usage, err := db.Select[usageRow](r, `select model, count(*) as calls, sum(cost_usd)::numeric(12, 4)::text as cost
		from ai_generations where created_at >= ? group by model order by model`, date.Now(r).AddDate(0, 0, -30))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/AI", inertia.Props{
		"settings": settings,
		"models":   options,
		"usage":    usage,
	})
}

type UpdateSettings struct {
	Model    string  `json:"model"`
	Fallback *string `json:"fallback"`
}

func (f *UpdateSettings) Rules() validation.Rules {
	choices := make([]string, 0, len(llm.Models))
	for _, m := range llm.Models {
		choices = append(choices, string(m))
	}

	return validation.For(f,
		rule.Field(&f.Model, rule.Required, rule.In(choices...)),
		rule.Field(&f.Fallback, rule.In(choices...)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateSettings]()
	if err != nil {
		return web.Fail(err)
	}

	settings := llm.Settings{Model: llm.Model(form.Model)}
	if form.Fallback != nil {
		settings.Fallback = llm.Model(*form.Fallback)
	}
	if err := llm.SaveSettings(r, settings); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "AI ayarları kaydedildi.")

	return web.RedirectRoute("settings.ai.edit")
}
