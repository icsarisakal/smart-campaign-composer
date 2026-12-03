package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/aisettings"
	"app/handlers/auditlogs"
	"app/handlers/brandsettings"
	"app/handlers/campaignanswers"
	"app/handlers/campaignapprovals"
	"app/handlers/campaigncancellations"
	"app/handlers/campaigncontents"
	"app/handlers/campaignplans"
	"app/handlers/campaignregenerations"
	"app/handlers/campaignretries"
	"app/handlers/campaigns"
	"app/handlers/campaignschedules"
	"app/handlers/campaignsegments"
	"app/handlers/campaignsummaries"
	"app/handlers/dashboard"
	"app/handlers/segmentdrafts"
	"app/handlers/segmentlab"
	"app/handlers/segmentpreviews"
	"app/handlers/themechats"
	"app/handlers/themedefaults"
	"app/handlers/themepreviews"
	"app/handlers/themerestores"
	"app/handlers/themes"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response { return web.RedirectRoute("dashboard") })
	route.Get("/dashboard", dashboard.Index).Name("dashboard")

	route.Get("/campaigns", campaigns.Index).Name("campaigns.index")
	route.Get("/campaigns/create", campaigns.Create).Name("campaigns.create")
	route.Post("/campaigns", campaigns.Store).Name("campaigns.store")
	route.Get("/campaigns/{campaign}", campaigns.Show).Name("campaigns.show")
	route.Post("/campaigns/{campaign}/answers", campaignanswers.Store).Name("campaigns.answers.store")
	route.Post("/campaigns/{campaign}/regenerations", campaignregenerations.Store).Name("campaigns.regenerations.store")
	route.Post("/campaigns/{campaign}/approvals", campaignapprovals.Store).Name("campaigns.approvals.store")
	route.Put("/campaigns/{campaign}/plan", campaignplans.Update).Name("campaigns.plan.update")
	route.Put("/campaigns/{campaign}/segment", campaignsegments.Update).Name("campaigns.segment.update")
	route.Put("/campaigns/{campaign}/contents/{content}", campaigncontents.Update).Name("campaigns.contents.update")
	route.Post("/campaigns/{campaign}/schedule", campaignschedules.Store).Name("campaigns.schedule.store")
	route.Put("/campaigns/{campaign}/schedule", campaignschedules.Update).Name("campaigns.schedule.update")
	route.Delete("/campaigns/{campaign}/schedule", campaignschedules.Destroy).Name("campaigns.schedule.destroy")
	route.Post("/campaigns/{campaign}/cancellation", campaigncancellations.Store).Name("campaigns.cancellation.store")
	route.Post("/campaigns/{campaign}/retry", campaignretries.Store).Name("campaigns.retry.store")
	route.Post("/campaigns/{campaign}/summaries", campaignsummaries.Store).Name("campaigns.summaries.store")

	route.Get("/segments/lab", segmentlab.Show).Name("segments.lab")
	route.Post("/segments/lab/drafts", segmentdrafts.Store).Name("segments.lab.drafts.store")
	route.Post("/segments/lab/previews", segmentpreviews.Store).Name("segments.lab.previews.store")

	route.Get("/themes", themes.Index).Name("themes.index")
	route.Post("/themes", themes.Store).Name("themes.store")
	route.Get("/themes/{theme}", themes.Edit).Name("themes.edit")
	route.Put("/themes/{theme}", themes.Update).Name("themes.update")
	route.Post("/themes/{theme}/default", themedefaults.Store).Name("themes.default.store")
	route.Post("/themes/{theme}/chat", themechats.Store).Name("themes.chat.store")
	route.Post("/themes/{theme}/previews", themepreviews.Store).Name("themes.previews.store")
	route.Post("/themes/{theme}/revisions/{revision}/restore", themerestores.Store).Name("themes.revisions.restore")

	route.Get("/audit", auditlogs.Index).Name("audit.index")

	route.Get("/settings/brand", brandsettings.Edit).Name("settings.brand.edit")
	route.Put("/settings/brand", brandsettings.Update).Name("settings.brand.update")
	route.Get("/settings/ai", aisettings.Edit).Name("settings.ai.edit")
	route.Put("/settings/ai", aisettings.Update).Name("settings.ai.update")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
