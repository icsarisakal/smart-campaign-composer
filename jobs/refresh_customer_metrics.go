package jobs

import (
	"context"

	"app/actions"
)

type RefreshCustomerMetrics struct{}

func (RefreshCustomerMetrics) JobName() string { return "customers.refresh-metrics" }

func (RefreshCustomerMetrics) Handle(ctx context.Context) error {
	return actions.RefreshCustomerMetrics(ctx)
}
