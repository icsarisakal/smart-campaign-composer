// Package themepreviews renders unsaved theme edits with sample content.
package themepreviews

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/theme"
)

type StorePreview struct {
	HTML string  `json:"html"`
	CSS  *string `json:"css"`
}

func (f *StorePreview) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.HTML, rule.Required))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePreview]()
	if err != nil {
		return web.Fail(err)
	}

	css := ""
	if form.CSS != nil {
		css = *form.CSS
	}
	if problems := theme.Validate(form.HTML, css); len(problems) > 0 {
		return web.Invalid("html", strings.Join(problems, "\n"))
	}

	preview, err := theme.Preview(r, form.HTML, css)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "preview", preview)

	return web.Back()
}
