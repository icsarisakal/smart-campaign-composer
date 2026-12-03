package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestCustomersSeederBuildsCustomersWithConsentsEventsAndMetrics(t *testing.T) {
	t.Setenv("SEED_CUSTOMERS", "50")
	client := tests.SignedIn(t)

	client.Seed("customers")

	client.AssertDatabaseCount("customers", 50)
	client.AssertDatabaseCount("customer_metrics", 50)

	counts, err := db.SelectOne[struct {
		Events   int64
		Consents int64
		Orders   int64
	}](client.Context(), `select
		(select count(*) from customer_events) as events,
		(select count(*) from customer_consents) as consents,
		(select coalesce(sum(total_orders), 0) from customer_metrics) as orders`)
	if err != nil {
		t.Fatal(err)
	}
	if counts.Events == 0 || counts.Consents == 0 || counts.Orders == 0 {
		t.Errorf("seeded %+v, want events, consents and orders", counts)
	}
}

func TestCustomersSeederLeavesASeededDatabaseAlone(t *testing.T) {
	t.Setenv("SEED_CUSTOMERS", "20")
	client := tests.SignedIn(t)

	client.Seed("customers")
	client.Seed("customers")

	client.AssertDatabaseCount("customers", 20)
}
