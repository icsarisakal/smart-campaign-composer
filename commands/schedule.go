package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/activity"
	"app/jobs"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Job(jobs.RefreshCustomerMetrics{}).DailyAt("03:00").OnOneRunner()
	s.Job(activity.CreatePartitions{}).DailyAt("02:00").OnOneRunner()
	// Send batches are only read while a campaign is sending.
	s.Command("queue:prune-batches --hours=168").Daily().OnOneRunner()

	// A worker that dies between saving a run and queueing its wake-up strands the run...
	s.Command("workflow:recover").EveryFiveMinutes().OnOneRunner()
	s.Command("workflow:prune --hours 168").Daily().OnOneRunner()
}
