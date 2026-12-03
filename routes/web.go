package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/aisettings"
	"app/handlers/brandsettings"
	"app/handlers/segmentdrafts"
	"app/handlers/segmentlab"
	"app/handlers/segmentpreviews"
	"app/handlers/themechats"
	"app/handlers/themedefaults"
	"app/handlers/themepreviews"
	"app/handlers/themerestores"
	"app/handlers/themes"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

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

	route.Get("/settings/brand", brandsettings.Edit).Name("settings.brand.edit")
	route.Put("/settings/brand", brandsettings.Update).Name("settings.brand.update")
	route.Get("/settings/ai", aisettings.Edit).Name("settings.ai.edit")
	route.Put("/settings/ai", aisettings.Update).Name("settings.ai.update")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
