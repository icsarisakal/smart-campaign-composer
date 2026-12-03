package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A campaign's summary keeps Claude's highlights, the figures it was written from,
// and whether the 48-hour window or the marketer asked for it. While Claude writes
// it the campaign shows the summarizing stage.
func addCampaignSummaries(ctx context.Context) error {
	err := schema.Alter(ctx, "campaign_insights", func(table *schema.Blueprint) {
		table.JSONB("highlights").Default("[]")
		table.JSONB("metrics").Default("{}")
		table.Enum("source", "window", "manual").Default("window")
	})
	if err != nil {
		return err
	}

	return execAll(ctx,
		`alter table campaigns drop constraint campaigns_stage_check,
			add constraint campaigns_stage_check check (stage in ('generating', 'clarifying', 'review', 'scheduled', 'ready_to_send', 'sending', 'sent', 'summarizing', 'failed', 'cancelled'))`,
	)
}
