// Package audit records who changed what, in the same transaction as the change
// (design.md §8). Callers name the action and the actor themselves: many writes are
// bulk updates that fire no model events, and only the caller knows whether the
// marketer, the application or Claude made the change.
package audit

import (
	"context"
	"encoding/json"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

// Entity types.
const (
	Campaign    = "campaign"
	Settings    = "settings"
	BrandTheme  = "brand_theme"
	Customer    = "customer"
	Suppression = "suppression"
	User        = "user"
)

// Entry is one change. Diff holds the fields that changed, each as Change(old, new),
// and any context the action needs, such as the part it applies to.
type Entry struct {
	EntityType string
	EntityID   int64
	Action     string
	Actor      models.Actor
	Diff       map[string]any
}

// Change is a field's value before and after.
func Change(old, new any) map[string]any {
	return map[string]any{"old": old, "new": new}
}

// Record writes e. Call it with the transaction's ctx, so the entry commits or rolls
// back with the change it describes.
func Record(ctx context.Context, e Entry) error {
	diff := e.Diff
	if diff == nil {
		diff = map[string]any{}
	}
	encoded, err := json.Marshal(diff)
	if err != nil {
		return err
	}

	// A change made in a request keeps the signed-in user; jobs and workflow steps
	// have none, and auth.ID returns "" there.
	var userID *int64
	if id, err := strconv.ParseInt(auth.ID(ctx), 10, 64); err == nil {
		userID = &id
	}

	_, err = db.Exec(ctx, `insert into audit_logs (entity_type, entity_id, action, actor, user_id, diff, created_at)
		values (?, ?, ?, ?, ?, ?::jsonb, ?::timestamp)`,
		e.EntityType, e.EntityID, e.Action, e.Actor, userID, string(encoded), date.Now(ctx).UTC())

	return err
}
