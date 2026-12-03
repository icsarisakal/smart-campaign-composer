package feature_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestAuditLogsAreAppendOnly(t *testing.T) {
	client := tests.SignedIn(t)
	ctx := client.Context()

	_, err := db.Exec(ctx, "insert into audit_logs (entity_type, entity_id, action, actor) values ('campaign', 1, 'created', 'user')")
	if err != nil {
		t.Fatalf("insert failed: %v", err)
	}
	client.AssertDatabaseCount("audit_logs", 1)

	for _, statement := range []string{
		"update audit_logs set action = 'edited'",
		"delete from audit_logs",
		"truncate audit_logs",
	} {
		err := db.Transaction(ctx, func(ctx context.Context) error {
			_, err := db.Exec(ctx, statement)
			return err
		})
		if err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%q: err = %v, want the append-only rejection", statement, err)
		}
	}

	client.AssertDatabaseHas("audit_logs", db.Values{"action": "created"})
}

func TestActivityLogsRouteRowsToMonthlyAndDefaultPartitions(t *testing.T) {
	client := tests.SignedIn(t)
	ctx := client.Context()

	_, err := db.Exec(ctx, "insert into activity_logs (type, message, created_at) values ('test', 'now', ?), ('test', 'far future', '2099-01-01')", client.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}

	partitions, err := db.Select[string](ctx, "select tableoid::regclass::text from activity_logs order by created_at")
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"activity_logs_" + client.Now().UTC().Format("2006_01"), "activity_logs_default"}
	if strings.Join(partitions, ",") != strings.Join(want, ",") {
		t.Errorf("partitions = %v, want %v", partitions, want)
	}
}
