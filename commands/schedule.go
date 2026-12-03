package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/jobs"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Job(jobs.RefreshCustomerMetrics{}).DailyAt("03:00").OnOneRunner()
}
