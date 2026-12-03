package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCustomerTables(ctx context.Context) error {
	err := schema.Create(ctx, "customers", func(table *schema.Blueprint) {
		table.ID()
		table.String("external_id").Length(64).Unique()
		table.String("first_name").Length(100)
		table.String("last_name").Length(100)
		table.String("email").Nullable().Index()
		table.String("phone").Length(20).Nullable().Index()
		table.Enum("gender", "female", "male", "unspecified").Default("unspecified")
		table.Date("birth_date").Nullable()
		table.String("city").Length(100).Nullable().Index()
		table.String("language").Length(8).Default("tr")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "customer_consents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("customer_id").Constrained().CascadeOnDelete()
		table.Enum("channel", "sms", "email")
		table.Enum("status", "opt_in", "opt_out")
		table.Enum("source", "iys", "form", "import")
		table.String("iys_ref").Length(64).Nullable()
		table.Timestamps()

		table.Unique("customer_id", "channel")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "customer_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("customer_id").Constrained().CascadeOnDelete()
		table.String("event_type").Length(50)
		table.JSONB("properties").Default("{}")
		table.Timestamp("occurred_at")
		table.Timestamp("created_at").Nullable()

		table.Index("customer_id", "event_type", "occurred_at")
		table.Index("event_type", "occurred_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "customer_metrics", func(table *schema.Blueprint) {
		table.ForeignID("customer_id").Primary().Constrained().CascadeOnDelete()
		table.Integer("total_orders").Default(0)
		table.Decimal("total_spent", 12, 2).Default(0)
		table.Decimal("avg_order_value", 12, 2).Default(0)
		table.Timestamp("last_order_at").Nullable()
		table.Timestamp("last_seen_at").Nullable()
		table.Timestamps()
	})
}
