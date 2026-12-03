// Package campaignapprovals records the marketer's approval or rejection of one part.
package campaignapprovals

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/campaigns"
	"app/models"
)

type StoreApproval struct {
	Part     string `json:"part"`
	Decision string `json:"decision"`
}

func (f *StoreApproval) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Part, rule.Required, rule.In(
			string(campaigns.PartPlan), string(campaigns.PartSegment),
			string(campaigns.PartSMS), string(campaigns.PartEmailA), string(campaigns.PartEmailB),
		)),
		rule.Field(&f.Decision, rule.Required, rule.In(string(models.Approved), string(models.Rejected), string(models.Pending))),
	)
}

func Store(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreApproval]()
	if err != nil {
		return web.Fail(err)
	}

	err = campaigns.SetApproval(r, c.ID, campaigns.Part(form.Part), models.Approval(form.Decision))
	if message, ok := campaigns.Explain(err); ok {
		inertia.Flash(r, "error", message)
		return web.Back()
	}
	if err != nil {
		return web.Invalid("part", err.Error())
	}

	return web.RedirectRoute("campaigns.show", "campaign", c.ID)
}
