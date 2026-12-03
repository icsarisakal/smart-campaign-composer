// Package segmentpreviews previews a segment definition edited on the lab page.
package segmentpreviews

import (
	"encoding/json"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/segment"
)

type StorePreview struct {
	Definition string `json:"definition"`
}

func (f *StorePreview) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Definition, rule.Required, rule.Max(50_000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePreview]()
	if err != nil {
		return web.Fail(err)
	}

	def, err := segment.Parse([]byte(form.Definition))
	if err != nil {
		return web.Invalid("definition", "JSON okunamadı: "+err.Error())
	}

	catalog, err := segment.Load(r)
	if err != nil {
		return web.Fail(err)
	}
	if problems := segment.Validate(def, catalog); len(problems) > 0 {
		return web.Invalid("definition", strings.Join(problems, "\n"))
	}

	preview, err := segment.Run(r, catalog, def)
	if err != nil {
		return web.Fail(err)
	}

	encoded, err := json.MarshalIndent(def, "", "  ")
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "definition", string(encoded))
	inertia.Flash(r, "preview", preview)

	return web.Back()
}
