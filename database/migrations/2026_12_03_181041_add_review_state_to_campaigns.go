package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The review screen needs more than status: which phase the workflow is in, each
// part's approval, and whether a part was built from an older plan.
func addReviewStateToCampaigns(ctx context.Context) error {
	err := schema.Alter(ctx, "campaigns", func(table *schema.Blueprint) {
		table.Enum("stage", "generating", "clarifying", "review", "scheduled", "ready_to_send", "failed", "cancelled").Default("generating")
		table.Enum("plan_approval", "pending", "approved", "rejected").Default("pending")
		table.Integer("plan_version").Default(0)
		table.Enum("segment_approval", "pending", "approved", "rejected").Default("pending")
		table.Boolean("segment_stale").Default(false)
		table.JSONB("clarifications").Default("[]")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "campaign_contents", func(table *schema.Blueprint) {
		table.JSONB("blocks").Nullable()
		table.Boolean("stale").Default(false)
	})
}
