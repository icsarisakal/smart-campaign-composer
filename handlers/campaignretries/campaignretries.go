// Package campaignretries continues a failed campaign workflow from the step that
// failed.
package campaignretries

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/campaigns"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	if c.Stage != models.StageFailed || c.WorkflowRunID == nil {
		return web.Invalid("retry", "Yalnızca hatayla duran bir kampanya yeniden denenebilir.")
	}

	if err := campaigns.PrepareRetry(r, c.ID); err != nil {
		return web.Fail(err)
	}
	retried, err := workflow.From(r).Retry(r, workflow.RunID(*c.WorkflowRunID))
	if err != nil {
		return web.Fail(err)
	}
	if !retried {
		inertia.Flash(r, "error", "Workflow yeniden başlatılamadı.")
	}

	return web.RedirectRoute("campaigns.show", "campaign", c.ID)
}
