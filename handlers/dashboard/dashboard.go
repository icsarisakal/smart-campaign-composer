// Package dashboard shows the results of the campaigns sent in a recent period.
package dashboard

import (
	"slices"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/analytics"
)

const defaultDays = 30

func Index(r *web.Request) *web.Response {
	days, err := strconv.Atoi(r.URL.Query().Get("days"))
	if err != nil || !slices.Contains(analytics.Periods, days) {
		days = defaultDays
	}

	overview, err := analytics.Overview(r, days)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard/Index", inertia.Props{"dashboard": overview, "periods": analytics.Periods})
}
