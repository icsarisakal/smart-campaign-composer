// Package campaignsummaries asks Claude for a sent campaign's summary: through the
// campaign's run while it waits for its window, or with a queued job afterwards.
package campaignsummaries

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/insights"
	"app/models"
	"app/workflows"
)

func Store(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	switch {
	case c.Status != models.Sent:
		inertia.Flash(r, "error", "Yalnızca gönderilmiş bir kampanya özetlenebilir.")
		return web.Back()
	case c.Stage == models.StageSummarizing:
		inertia.Flash(r, "error", "Claude bu kampanyayı zaten özetliyor.")
		return web.Back()
	}

	if err := insights.MarkSummarizing(r, c.ID); err != nil {
		return web.Fail(err)
	}
	resumed, err := workflow.Resume(r, workflows.SummarizeFor(c.ID), true)
	if err != nil {
		return web.Fail(err)
	}
	if resumed == workflow.ResumeNotFound {
		if _, err := queue.Dispatch(r, insights.SummarizeCampaign{CampaignID: c.ID}); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Claude sonuçları özetliyor.")

	return web.RedirectRoute("campaigns.show", "campaign", c.ID)
}
