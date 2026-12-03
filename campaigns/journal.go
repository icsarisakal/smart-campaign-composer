package campaigns

import (
	"context"

	"app/activity"
	"app/audit"
	"app/models"
)

// journal records a change to the campaign in the audit log, in ctx's transaction,
// and puts line on the campaign's timeline. diff goes to the audit log only.
func journal(ctx context.Context, id int64, actor models.Actor, action string, diff map[string]any, line string) error {
	if err := audit.Record(ctx, audit.Entry{EntityType: audit.Campaign, EntityID: id, Action: action, Actor: actor, Diff: diff}); err != nil {
		return err
	}
	if line != "" {
		activity.Log(ctx, id, actor, action, line, nil)
	}

	return nil
}
