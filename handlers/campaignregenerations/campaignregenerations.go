// Package campaignregenerations asks the workflow to rewrite one part of a campaign,
// optionally with the marketer's feedback.
package campaignregenerations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/campaigns"
	"app/models"
	"app/workflows"
)

var parts = []string{
	string(campaigns.PartPlan), string(campaigns.PartSegment),
	string(campaigns.PartSMS), string(campaigns.PartEmailA), string(campaigns.PartEmailB),
}

type StoreRegeneration struct {
	Part     string  `json:"part"`
	Feedback *string `json:"feedback"`
}

func (f *StoreRegeneration) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Part, rule.Required, rule.In(parts...)),
		rule.Field(&f.Feedback, rule.Max(2000)),
	)
}

func Store(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreRegeneration]()
	if err != nil {
		return web.Fail(err)
	}

	err = campaigns.StartRegenerating(r, c.ID)
	if message, ok := campaigns.Explain(err); ok {
		inertia.Flash(r, "error", message)
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	command := workflows.Command{Action: workflows.Regenerate, Part: campaigns.Part(form.Part)}
	if form.Feedback != nil {
		command.Feedback = *form.Feedback
	}
	resumed, err := workflow.Resume(r, workflows.CommandsFor(c.ID), command)
	if err != nil {
		return web.Fail(err)
	}
	if resumed == workflow.ResumeNotFound {
		if err := campaigns.OpenReview(r, c.ID); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "error", "Kampanyanın workflow'u komut beklemiyor.")
	}

	return web.RedirectRoute("campaigns.show", "campaign", c.ID)
}
