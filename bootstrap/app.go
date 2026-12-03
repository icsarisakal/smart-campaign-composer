package bootstrap

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/activity"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/metrics"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/workflows"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Workflows: workflows.All,
		Ticks: []laravel.Tick{
			// Campaign timelines are buffered in each process and written in batches.
			{Name: "activity.flush", Every: 2 * time.Second, Run: activity.Flush, RunOnShutdown: true},
			// Gauges read from the database are reported by the server only.
			{
				Name: "metrics.refresh", Every: 15 * time.Second, Immediately: true, Run: metrics.Refresh,
				When: func(host laravel.Host) bool { return host.IsServer() },
			},
			// A worker has no HTTP server; it serves its metrics on a port of its own.
			{
				Name: "metrics.serve", Every: time.Minute, Immediately: true, Run: serveMetrics,
				When: func(host laravel.Host) bool { return host.IsWorker() },
			},
		},

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}

func serveMetrics(ctx context.Context) error {
	metrics.Serve(services.From(ctx).MetricsAddr)

	return nil
}
