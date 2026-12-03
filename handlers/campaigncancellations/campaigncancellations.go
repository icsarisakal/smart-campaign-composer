// Package campaigncancellations cancels a campaign and its workflow at once.
package campaigncancellations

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

	err = campaigns.Cancel(r, c.ID)
	if message, ok := campaigns.Explain(err); ok {
		inertia.Flash(r, "error", message)
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	// A step that is running finishes; nothing starts after it...
	if c.WorkflowRunID != nil {
		if _, err := workflow.Cancel(r, workflow.RunID(*c.WorkflowRunID), "cancelled from the review screen"); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Kampanya iptal edildi.")

	return web.RedirectRoute("campaigns.show", "campaign", c.ID)
}
