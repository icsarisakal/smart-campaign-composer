// Package clienterrors takes the browser's JavaScript errors and logs them, so they
// reach Loki beside the server's logs (design.md §8).
package clienterrors

import (
	"errors"
	"log/slog"
	"net/http"
	"unicode/utf8"

	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/metrics"
)

// Report is what the browser sends about one error.
type Report struct {
	Message        string `json:"message"`
	Stack          string `json:"stack"`
	ComponentStack string `json:"component_stack"`
	URL            string `json:"url"`
	Source         string `json:"source"`
}

const (
	maxMessage = 500
	maxStack   = 4000
)

// perMinute keeps a page stuck in an error loop from flooding the logs.
var perMinute = rate.PerMinute(30)

func Store(r *web.Request) *web.Response {
	if _, err := rate.Attempt(r, "client-errors:"+r.IP(), perMinute); err != nil {
		if _, throttled := errors.AsType[*rate.TooManyAttemptsError](err); throttled {
			return web.NoContent().WithStatus(http.StatusTooManyRequests)
		}
		return web.Fail(err)
	}

	report, err := r.JSON[Report]()
	if err != nil || report.Message == "" {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	source := report.Source
	if source != "boundary" && source != "window" && source != "promise" {
		source = "other"
	}
	metrics.ClientErrors.WithLabelValues(source).Inc()
	slog.WarnContext(r, "client error",
		"error_message", truncate(report.Message, maxMessage),
		"stack", truncate(report.Stack, maxStack),
		"component_stack", truncate(report.ComponentStack, maxStack),
		"page", truncate(report.URL, maxMessage),
		"source", source,
		"user_agent", truncate(r.UserAgent(), maxMessage),
	)

	return web.NoContent()
}

func truncate(s string, limit int) string {
	if utf8.RuneCountInString(s) <= limit {
		return s
	}

	return string([]rune(s)[:limit]) + "…"
}
