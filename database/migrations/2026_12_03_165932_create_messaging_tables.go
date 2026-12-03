package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMessagingTables(ctx context.Context) error {
	err := schema.Create(ctx, "messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("campaign_id").Constrained().CascadeOnDelete()
		table.ForeignID("campaign_content_id").Constrained().CascadeOnDelete()
		table.ForeignID("customer_id").Constrained().CascadeOnDelete()
		table.Enum("channel", "sms", "email")
		table.String("to_address")
		table.Enum("status", "queued", "sent", "delivered", "failed").Default("queued")
		table.String("idempotency_key").Unique()
		table.String("provider_msg_id").Length(100).Nullable().Index()
		table.SmallInteger("attempts").Default(0)
		table.Text("error").Nullable()
		table.Timestamp("sent_at").Nullable()
		table.Timestamps()

		table.Index("campaign_id", "status")
		table.Index("customer_id", "channel", "sent_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "message_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("message_id").Constrained().CascadeOnDelete()
		table.Enum("type", "delivered", "opened", "clicked", "converted", "unsubscribed", "failed")
		table.JSONB("payload").Default("{}")
		table.Timestamp("occurred_at")
		table.Timestamp("created_at").Nullable()

		table.Index("message_id", "type")
		table.Index("type", "occurred_at")
	})
}
