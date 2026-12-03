package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/clienterrors"
	"app/handlers/deliveryevents"
	"app/metrics"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/webhooks/{channel}", deliveryevents.Store).Name("webhooks.store")
	route.Post("/client-errors", clienterrors.Store).Name("client-errors.store")
	// Prometheus scrapes the server here; API routes keep it away from sessions.
	route.Handle("/metrics", metrics.Handler())
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
