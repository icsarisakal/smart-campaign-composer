package activity

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// monthsAhead is how many months past the current one always have a partition.
const monthsAhead = 3

// CreatePartitions makes sure activity_logs has a partition for this month and the
// next three. The migration made the first ones; this keeps them coming. Lines for a
// month without a partition land in the default partition, so a missed run loses
// nothing.
type CreatePartitions struct{}

func (CreatePartitions) JobName() string { return "activity.partitions" }

func (CreatePartitions) Handle(ctx context.Context) error {
	now := date.Now(ctx).UTC()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	for range monthsAhead + 1 {
		next := month.AddDate(0, 1, 0)
		_, err := db.Exec(ctx, fmt.Sprintf(
			"create table if not exists activity_logs_%s partition of activity_logs for values from ('%s') to ('%s')",
			month.Format("2006_01"), month.Format(time.DateOnly), next.Format(time.DateOnly),
		))
		if err != nil {
			// The default partition already holds lines of that month; they stay there.
			slog.WarnContext(ctx, "activity partition not created", "month", month.Format("2006-01"), "error", err)
		}
		month = next
	}

	return nil
}
