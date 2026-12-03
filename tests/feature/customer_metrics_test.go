package feature_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestRefreshCustomerMetricsSumsPurchasesAndTracksActivity(t *testing.T) {
	client := tests.SignedIn(t)
	now := client.Now().UTC()

	buyer := client.Create(factories.Customer)
	idle := client.Create(factories.Customer)
	client.Create(factories.CustomerEvent.For("customer", buyer).State(factories.PurchaseOf(100.50, now.Add(-48*time.Hour))))
	client.Create(factories.CustomerEvent.For("customer", buyer).State(factories.PurchaseOf(49.50, now.Add(-24*time.Hour))))
	client.Create(factories.CustomerEvent.For("customer", buyer), func(e *models.CustomerEvent) {
		e.OccurredAt = now.Add(-time.Hour)
	})

	refreshMetrics(t, client)

	metrics := findMetrics(t, client, buyer.ID)
	if metrics.TotalOrders != 2 {
		t.Errorf("total_orders = %d, want 2", metrics.TotalOrders)
	}
	assertDecimal(t, "total_spent", metrics.TotalSpent, "150.00")
	assertDecimal(t, "avg_order_value", metrics.AvgOrderValue, "75.00")
	assertTime(t, "last_order_at", metrics.LastOrderAt, now.Add(-24*time.Hour))
	assertTime(t, "last_seen_at", metrics.LastSeenAt, now.Add(-time.Hour))

	loaded, err := model.Query[models.Customer]().With("metrics").Find(client.Context(), buyer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Metrics == nil || loaded.Metrics.TotalOrders != 2 {
		t.Errorf("customer.metrics = %+v, want the refreshed row", loaded.Metrics)
	}

	empty := findMetrics(t, client, idle.ID)
	if empty.TotalOrders != 0 || !empty.TotalSpent.IsZero() || empty.LastOrderAt != nil || empty.LastSeenAt != nil {
		t.Errorf("customer without events got %+v, want a zero row", empty)
	}
}

func TestRefreshCustomerMetricsUpdatesExistingRows(t *testing.T) {
	client := tests.SignedIn(t)
	now := client.Now().UTC()
	customer := client.Create(factories.Customer)
	client.Create(factories.CustomerEvent.For("customer", customer).State(factories.PurchaseOf(10, now.Add(-time.Hour))))
	refreshMetrics(t, client)

	client.Create(factories.CustomerEvent.For("customer", customer).State(factories.PurchaseOf(30, now)))
	refreshMetrics(t, client)

	metrics := findMetrics(t, client, customer.ID)
	if metrics.TotalOrders != 2 {
		t.Errorf("total_orders = %d, want 2", metrics.TotalOrders)
	}
	assertDecimal(t, "total_spent", metrics.TotalSpent, "40.00")
}

func refreshMetrics(t *testing.T, client interface{ Context() context.Context }) {
	t.Helper()
	if err := actions.RefreshCustomerMetrics(client.Context()); err != nil {
		t.Fatal(err)
	}
}

func findMetrics(t *testing.T, client interface{ Context() context.Context }, customerID int64) models.CustomerMetric {
	t.Helper()
	metrics, err := model.Find[models.CustomerMetric](client.Context(), customerID)
	if err != nil {
		t.Fatal(err)
	}

	return metrics
}

func assertDecimal(t *testing.T, name string, got numeric.Decimal, want string) {
	t.Helper()
	if !got.Equal(numeric.MustParse(want)) {
		t.Errorf("%s = %s, want %s", name, got, want)
	}
}

func assertTime(t *testing.T, name string, got *time.Time, want time.Time) {
	t.Helper()
	if got == nil {
		t.Errorf("%s is nil, want %s", name, want)
		return
	}
	if diff := got.Sub(want).Abs(); diff > time.Millisecond {
		t.Errorf("%s = %s, want %s", name, got, want)
	}
}
