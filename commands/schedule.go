package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/jobs"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Job(jobs.RefreshCustomerMetrics{}).DailyAt("03:00").OnOneRunner()

	// A worker that dies between saving a run and queueing its wake-up strands the run...
	s.Command("workflow:recover").EveryFiveMinutes().OnOneRunner()
	s.Command("workflow:prune --hours 168").Daily().OnOneRunner()
}
