package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/aisettings"
	"app/handlers/segmentdrafts"
	"app/handlers/segmentlab"
	"app/handlers/segmentpreviews"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Get("/segments/lab", segmentlab.Show).Name("segments.lab")
	route.Post("/segments/lab/drafts", segmentdrafts.Store).Name("segments.lab.drafts.store")
	route.Post("/segments/lab/previews", segmentpreviews.Store).Name("segments.lab.previews.store")

	route.Get("/settings/ai", aisettings.Edit).Name("settings.ai.edit")
	route.Put("/settings/ai", aisettings.Update).Name("settings.ai.update")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
