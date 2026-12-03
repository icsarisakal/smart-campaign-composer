package bootstrap

import (
	"context"
	"net/url"
	"os"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/activity"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/mails"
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
			// Outside local and testing only trusted hosts are served. Other containers
			// call the app by its service name: the mock provider's webhooks, Prometheus.
			m.Replace(middleware.TrustHosts{Hosts: trustedHosts(cfg)})

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		// Sign-in skips deactivated users; see models.Users.
		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},
		Register: func(app *laravel.Registrar) error {
			app.Mailer("smtp", mails.SMTP{
				Host: app.Env().String("SMTP_HOST", "127.0.0.1"),
				Port: app.Env().Int("SMTP_PORT", 1025),
			})

			return nil
		},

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

// share gives every page the signed-in user and the permissions the frontend turns
// into CASL abilities. Hiding a button is only a convenience: each route checks its
// permission on the server.
func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":      config.From(r).App.Name,
		"status":    r.Session().Get("status"),
		"llmMocked": services.From(r).LLM.Mocked(),
	}
	if user := r.User[models.User](); user != nil {
		props["auth.user"] = map[string]any{
			"id": user.ID, "name": user.Name, "email": user.Email, "is_admin": user.IsAdmin,
			"must_change_password": user.MustChangePassword, "two_factor": user.TwoFactorEnabled(),
		}
		props["auth.permissions"] = user.Granted()
	}

	return props, nil
}

func serveMetrics(ctx context.Context) error {
	metrics.Serve(services.From(ctx).MetricsAddr)

	return nil
}

// trustedHosts is APP_URL's host and the hosts in TRUSTED_HOSTS (comma-separated).
func trustedHosts(cfg *config.Config) []string {
	var hosts []string
	if u, err := url.Parse(cfg.App.URL); err == nil && u.Hostname() != "" {
		hosts = append(hosts, u.Hostname())
	}
	for host := range strings.SplitSeq(os.Getenv("TRUSTED_HOSTS"), ",") {
		if host = strings.TrimSpace(host); host != "" {
			hosts = append(hosts, host)
		}
	}

	return hosts
}
