package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createCampaignTables(ctx context.Context) error {
	err := schema.Create(ctx, "brand_themes", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.LongText("html")
		table.LongText("css")
		table.JSONB("variables").Default("{}")
		table.Boolean("is_default").Default(false)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "create unique index brand_themes_single_default_unique on brand_themes (is_default) where is_default")
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "theme_revisions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("brand_theme_id").Constrained().CascadeOnDelete()
		table.LongText("html")
		table.LongText("css")
		table.Enum("source", "chat", "manual")
		table.Text("chat_prompt").Nullable()
		table.Timestamps()

		table.Index("brand_theme_id", "created_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "segments", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.JSONB("definition")
		table.Integer("estimated_size").Nullable()
		table.Timestamp("computed_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "campaigns", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Text("brief")
		table.JSONB("plan").Nullable()
		table.Enum("status", "draft", "scheduled", "sent", "cancelled").Default("draft")
		table.JSONB("channels").Default("[]")
		table.Boolean("ab_test").Default(false)
		table.ForeignID("segment_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("brand_theme_id").Nullable().Constrained().NullOnDelete()
		table.String("workflow_run_id").Length(36).Nullable().Unique()
		table.Timestamp("scheduled_at").Nullable()
		table.Timestamp("sending_started_at").Nullable()
		table.Timestamp("sent_at").Nullable()
		table.Text("last_error").Nullable()
		table.Timestamps()

		table.Index("status", "scheduled_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "campaign_contents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("campaign_id").Constrained().CascadeOnDelete()
		table.Enum("channel", "sms", "email")
		table.Enum("variant", "A", "B").Default("A")
		table.String("subject").Nullable()
		table.String("preheader").Nullable()
		table.Text("body_text").Nullable()
		table.LongText("body_html").Nullable()
		table.Enum("sms_encoding", "gsm7", "ucs2").Nullable()
		table.SmallInteger("sms_parts").Nullable()
		table.Enum("approval", "pending", "approved", "rejected").Default("pending")
		table.Integer("version").Default(1)
		table.Timestamps()

		table.Unique("campaign_id", "channel", "variant")
	})
}
