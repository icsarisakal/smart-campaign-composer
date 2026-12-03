// Package campaigns lists campaigns, starts new ones from a brief and shows the review
// screen.
package campaigns

import (
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/campaigns"
	"app/models"
	"app/sending"
	"app/workflows"
)

type summary struct {
	ID          int64                 `json:"id"`
	Name        string                `json:"name"`
	Status      models.CampaignStatus `json:"status"`
	Stage       models.Stage          `json:"stage"`
	Channels    []models.Channel      `json:"channels"`
	ScheduledAt *time.Time            `json:"scheduled_at"`
	CreatedAt   time.Time             `json:"created_at"`
}

func Index(r *web.Request) *web.Response {
	list, err := model.Query[models.Campaign]().OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	summaries := make([]summary, 0, len(list))
	for _, c := range list {
		summaries = append(summaries, summary{c.ID, c.Name, c.Status, c.Stage, c.Channels.V, c.ScheduledAt, c.CreatedAt})
	}

	return inertia.Render("Campaigns/Index", inertia.Props{"campaigns": summaries})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Campaigns/Create", nil)
}

type StoreCampaign struct {
	Brief string `json:"brief"`
}

func (f *StoreCampaign) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Brief, rule.Required, rule.Min(10), rule.Max(4000)))
}

// Store saves the draft and starts its workflow. The run claims its tokens at once:
// review commands sent while Claude is still writing are kept, and so are the send
// batch's wake-up and an early summary request that arrive before the run waits.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCampaign]()
	if err != nil {
		return web.Fail(err)
	}

	c, err := campaigns.Create(r, form.Brief)
	if err != nil {
		return web.Fail(err)
	}

	started, err := workflow.ClaimToken(workflows.CommandsFor(c.ID)).
		ClaimToken(sending.SentFor(c.ID)).
		ClaimToken(workflows.SummarizeFor(c.ID)).
		Attribute("campaign", fmt.Sprint(c.ID)).
		StartOnce(r, fmt.Sprintf("campaigns.%d", c.ID), workflows.CampaignLifecycle{CampaignID: c.ID})
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &c, db.Values{"workflow_run_id": string(started.ID)}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("campaigns.show", "campaign", c.ID)
}

func Show(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}

	props, err := review(r, c)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Campaigns/Show", props)
}
