// Package campaignplans saves the marketer's edit of a campaign's plan.
package campaignplans

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/campaigns"
	"app/models"
	"app/planning"
)

type UpdatePlan struct {
	Name                string   `json:"name"`
	Objective           string   `json:"objective"`
	Channels            []string `json:"channels"`
	AudienceDescription string   `json:"audience_description"`
	KeyMessage          string   `json:"key_message"`
	Tone                string   `json:"tone"`
	Offer               *string  `json:"offer"`
	TimingHint          *string  `json:"timing_hint"`
	ABTest              bool     `json:"ab_test"`
	Language            string   `json:"language"`
	Constraints         []string `json:"constraints"`
}

func (f *UpdatePlan) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Objective, rule.Required, rule.Max(1000)),
		rule.Field(&f.Channels, rule.Required, rule.Each(rule.In(string(models.SMS), string(models.Email)), rule.Distinct)),
		rule.Field(&f.AudienceDescription, rule.Required, rule.Max(2000)),
		rule.Field(&f.KeyMessage, rule.Required, rule.Max(1000)),
		rule.Field(&f.Tone, rule.Required, rule.Max(200)),
		rule.Field(&f.Language, rule.Required, rule.In("tr", "en")),
		rule.Field(&f.Constraints, rule.Max(20), rule.Each(rule.Max(500))),
	)
}

func Update(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdatePlan]()
	if err != nil {
		return web.Fail(err)
	}

	channels := make([]models.Channel, 0, len(form.Channels))
	for _, ch := range form.Channels {
		channels = append(channels, models.Channel(ch))
	}
	constraints := form.Constraints
	if constraints == nil {
		constraints = []string{}
	}

	problems, err := campaigns.UpdatePlan(r, c.ID, planning.Plan{
		Name: form.Name, Objective: form.Objective, Channels: channels, AudienceDescription: form.AudienceDescription,
		KeyMessage: form.KeyMessage, Tone: form.Tone, Offer: form.Offer, TimingHint: form.TimingHint,
		ABTest: form.ABTest, Language: form.Language, Constraints: constraints,
	})
	if message, ok := campaigns.Explain(err); ok {
		inertia.Flash(r, "error", message)
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}
	if len(problems) > 0 {
		return web.Invalid("plan", strings.Join(problems, "\n"))
	}

	inertia.Flash(r, "toast", "Plan kaydedildi. Segment ve içerik eski plana göre; gerekenleri yeniden üretin ya da düzenleyin.")

	return web.RedirectRoute("campaigns.show", "campaign", c.ID)
}
