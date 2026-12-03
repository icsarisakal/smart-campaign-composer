package metrics

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

// Handler serves the registry in the Prometheus text format.
func Handler() http.Handler {
	return promhttp.HandlerFor(Registry, promhttp.HandlerOpts{Registry: Registry})
}

var serving sync.Once

// Serve starts the process's metrics listener on addr, once. A queue worker calls it
// from a tick, as it has no HTTP server of its own; the listener lives as long as the
// process.
func Serve(addr string) {
	serving.Do(func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", Handler())
		server := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
		go func() {
			if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				slog.Error("metrics listener stopped", "addr", addr, "error", err)
			}
		}()
	})
}

// Refresh reads the gauges that come from the database: queue depth, failed jobs and
// campaigns by status. The server runs it on a tick, so only one process reports
// them.
func Refresh(ctx context.Context) error {
	type queued struct {
		Queue    string
		Pending  int64
		Delayed  int64
		Reserved int64
	}
	now := date.Now(ctx).UTC()
	rows, err := db.Select[queued](ctx, `select queue,
			count(*) filter (where reserved_at is null and available_at <= ?::timestamp) as pending,
			count(*) filter (where reserved_at is null and available_at > ?::timestamp) as delayed,
			count(*) filter (where reserved_at is not null) as reserved
		from jobs group by queue`, now, now)
	if err != nil {
		return err
	}
	QueueJobs.Reset()
	for _, r := range rows {
		QueueJobs.WithLabelValues(r.Queue, "pending").Set(float64(r.Pending))
		QueueJobs.WithLabelValues(r.Queue, "delayed").Set(float64(r.Delayed))
		QueueJobs.WithLabelValues(r.Queue, "reserved").Set(float64(r.Reserved))
	}

	failed, err := db.SelectOne[int64](ctx, "select count(*) from failed_jobs")
	if err != nil {
		return err
	}
	FailedJobs.Set(float64(failed))

	type counted struct {
		Status string
		Stage  string
		Count  int64
	}
	campaigns, err := db.Select[counted](ctx, "select status, stage, count(*) as count from campaigns group by status, stage")
	if err != nil {
		return err
	}
	Campaigns.Reset()
	for _, c := range campaigns {
		Campaigns.WithLabelValues(c.Status, c.Stage).Set(float64(c.Count))
	}

	return nil
}
