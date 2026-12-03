// Package campaignsegments saves the marketer's edit of a campaign's segment JSON.
package campaignsegments

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/campaigns"
	"app/models"
	"app/segment"
)

type UpdateSegment struct {
	Definition string `json:"definition"`
}

func (f *UpdateSegment) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Definition, rule.Required, rule.Max(50_000)))
}

func Update(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateSegment]()
	if err != nil {
		return web.Fail(err)
	}

	def, err := segment.Parse([]byte(form.Definition))
	if err != nil {
		return web.Invalid("definition", "JSON okunamadı: "+err.Error())
	}

	problems, err := campaigns.UpdateSegment(r, c.ID, def)
	if message, ok := campaigns.Explain(err); ok {
		inertia.Flash(r, "error", message)
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}
	if len(problems) > 0 {
		return web.Invalid("definition", strings.Join(problems, "\n"))
	}

	inertia.Flash(r, "toast", "Segment kaydedildi.")

	return web.RedirectRoute("campaigns.show", "campaign", c.ID)
}
