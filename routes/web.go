package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/access"
	"app/handlers/account"
	"app/handlers/accountpasswords"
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
	"app/handlers/recoverycodes"
	"app/handlers/segmentdrafts"
	"app/handlers/segmentlab"
	"app/handlers/segmentpreviews"
	"app/handlers/sessions"
	"app/handlers/setup"
	"app/handlers/themechats"
	"app/handlers/themedefaults"
	"app/handlers/themepreviews"
	"app/handlers/themerestores"
	"app/handlers/themes"
	"app/handlers/twofactor"
	"app/handlers/twofactorchallenges"
	"app/handlers/twofactorconfirmations"
	"app/handlers/userpasswordresets"
	"app/handlers/users"
	"app/handlers/usertwofactor"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	// Signing in. The first visit to a fresh install goes to setup, which creates the admin.
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
		route.Get("/two-factor-challenge", twofactorchallenges.Create).Name("two-factor.challenge")
		route.Post("/two-factor-challenge", twofactorchallenges.Store).Name("two-factor.challenge.store")
		route.Get("/setup", setup.Create).Name("setup")
		route.Post("/setup", setup.Store).Name("setup.store")
	})

	signedIn := route.Middleware(auth.Authenticate{}, access.PasswordChanged{})

	// A user with a temporary password may only reach these until they change it.
	signedIn.Post("/logout", sessions.Destroy).Name("logout").Without(access.PasswordChanged{})
	signedIn.Get("/account", account.Edit).Name("account.edit").Without(access.PasswordChanged{})
	signedIn.Put("/account/password", accountpasswords.Update).Name("account.password.update").Without(access.PasswordChanged{})

	signedIn.Post("/account/two-factor", twofactor.Store).Name("account.two-factor.store")
	signedIn.Delete("/account/two-factor", twofactor.Destroy).Name("account.two-factor.destroy")
	signedIn.Post("/account/two-factor/confirmation", twofactorconfirmations.Store).Name("account.two-factor.confirmation.store")
	signedIn.Post("/account/two-factor/recovery-codes", recoverycodes.Store).Name("account.two-factor.recovery-codes.store")

	signedIn.Get("/", func(r *web.Request) *web.Response {
		return web.Redirect(access.Home(r.User[models.User]()))
	}).Name("home")

	// Every part of the application checks its permission on the server (ADR-0012).
	can := func(p models.Permission) *routing.Router { return signedIn.Middleware(access.Requires{Permission: p}) }

	can(models.ViewDashboard).Get("/dashboard", dashboard.Index).Name("dashboard.index")

	viewCampaigns := can(models.ViewCampaigns)
	viewCampaigns.Get("/campaigns", campaigns.Index).Name("campaigns.index")
	viewCampaigns.Get("/campaigns/{campaign}", campaigns.Show).Name("campaigns.show")

	createCampaigns := can(models.CreateCampaigns)
	createCampaigns.Get("/campaigns/create", campaigns.Create).Name("campaigns.create")
	createCampaigns.Post("/campaigns", campaigns.Store).Name("campaigns.store")
	createCampaigns.Post("/campaigns/{campaign}/answers", campaignanswers.Store).Name("campaigns.answers.store")

	editCampaigns := can(models.EditCampaigns)
	editCampaigns.Post("/campaigns/{campaign}/regenerations", campaignregenerations.Store).Name("campaigns.regenerations.store")
	editCampaigns.Put("/campaigns/{campaign}/plan", campaignplans.Update).Name("campaigns.plan.update")
	editCampaigns.Put("/campaigns/{campaign}/segment", campaignsegments.Update).Name("campaigns.segment.update")
	editCampaigns.Put("/campaigns/{campaign}/contents/{content}", campaigncontents.Update).Name("campaigns.contents.update")
	editCampaigns.Post("/campaigns/{campaign}/summaries", campaignsummaries.Store).Name("campaigns.summaries.store")

	can(models.ApproveCampaigns).Post("/campaigns/{campaign}/approvals", campaignapprovals.Store).Name("campaigns.approvals.store")

	sendCampaigns := can(models.SendCampaigns)
	sendCampaigns.Post("/campaigns/{campaign}/schedule", campaignschedules.Store).Name("campaigns.schedule.store")
	sendCampaigns.Put("/campaigns/{campaign}/schedule", campaignschedules.Update).Name("campaigns.schedule.update")
	sendCampaigns.Delete("/campaigns/{campaign}/schedule", campaignschedules.Destroy).Name("campaigns.schedule.destroy")
	sendCampaigns.Post("/campaigns/{campaign}/cancellation", campaigncancellations.Store).Name("campaigns.cancellation.store")
	sendCampaigns.Post("/campaigns/{campaign}/retry", campaignretries.Store).Name("campaigns.retry.store")

	segmentLab := can(models.UseSegmentLab)
	segmentLab.Get("/segments/lab", segmentlab.Show).Name("segments.lab")
	segmentLab.Post("/segments/lab/drafts", segmentdrafts.Store).Name("segments.lab.drafts.store")
	segmentLab.Post("/segments/lab/previews", segmentpreviews.Store).Name("segments.lab.previews.store")

	manageThemes := can(models.ManageThemes)
	manageThemes.Get("/themes", themes.Index).Name("themes.index")
	manageThemes.Post("/themes", themes.Store).Name("themes.store")
	manageThemes.Get("/themes/{theme}", themes.Edit).Name("themes.edit")
	manageThemes.Put("/themes/{theme}", themes.Update).Name("themes.update")
	manageThemes.Post("/themes/{theme}/default", themedefaults.Store).Name("themes.default.store")
	manageThemes.Post("/themes/{theme}/chat", themechats.Store).Name("themes.chat.store")
	manageThemes.Post("/themes/{theme}/previews", themepreviews.Store).Name("themes.previews.store")
	manageThemes.Post("/themes/{theme}/revisions/{revision}/restore", themerestores.Store).Name("themes.revisions.restore")

	can(models.ViewAudit).Get("/audit", auditlogs.Index).Name("audit.index")

	manageBrand := can(models.ManageBrand)
	manageBrand.Get("/settings/brand", brandsettings.Edit).Name("settings.brand.edit")
	manageBrand.Put("/settings/brand", brandsettings.Update).Name("settings.brand.update")

	manageAI := can(models.ManageAI)
	manageAI.Get("/settings/ai", aisettings.Edit).Name("settings.ai.edit")
	manageAI.Put("/settings/ai", aisettings.Update).Name("settings.ai.update")

	admin := signedIn.Middleware(access.Admin{})
	admin.Get("/users", users.Index).Name("users.index")
	admin.Get("/users/create", users.Create).Name("users.create")
	admin.Post("/users", users.Store).Name("users.store")
	admin.Get("/users/{user}/edit", users.Edit).Name("users.edit")
	admin.Put("/users/{user}", users.Update).Name("users.update")
	admin.Post("/users/{user}/password-reset", userpasswordresets.Store).Name("users.password-reset.store")
	admin.Delete("/users/{user}/two-factor", usertwofactor.Destroy).Name("users.two-factor.destroy")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
