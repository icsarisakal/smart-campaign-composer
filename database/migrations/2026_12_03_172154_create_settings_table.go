package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.String("key").Length(64).Primary()
		table.JSONB("value")
		table.Timestamps()
	})
}
