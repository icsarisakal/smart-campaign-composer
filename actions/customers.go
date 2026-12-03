package actions

import (
	"context"
	"log/slog"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// RefreshCustomerMetrics recomputes customer_metrics for every customer from their
// events: order count, spend and average from purchase amounts, and the latest order
// and activity times. Customers without events get a zero row.
func RefreshCustomerMetrics(ctx context.Context) error {
	now := date.Now(ctx)

	result, err := db.Exec(ctx, refreshCustomerMetricsSQL, now, now)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	slog.InfoContext(ctx, "Customer metrics refreshed.", "customers", rows)

	return nil
}

const refreshCustomerMetricsSQL = `
insert into customer_metrics
	(customer_id, total_orders, total_spent, avg_order_value, last_order_at, last_seen_at, created_at, updated_at)
select
	c.id,
	count(e.id) filter (where e.event_type = 'purchase'),
	coalesce(sum((e.properties->>'amount')::numeric) filter (where e.event_type = 'purchase'), 0),
	coalesce(round(avg((e.properties->>'amount')::numeric) filter (where e.event_type = 'purchase'), 2), 0),
	max(e.occurred_at) filter (where e.event_type = 'purchase'),
	max(e.occurred_at),
	?,
	?
from customers c
left join customer_events e on e.customer_id = c.id
group by c.id
on conflict (customer_id) do update set
	total_orders = excluded.total_orders,
	total_spent = excluded.total_spent,
	avg_order_value = excluded.avg_order_value,
	last_order_at = excluded.last_order_at,
	last_seen_at = excluded.last_seen_at,
	updated_at = excluded.updated_at`
