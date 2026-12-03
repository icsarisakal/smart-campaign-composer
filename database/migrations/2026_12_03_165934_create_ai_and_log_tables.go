package migrations

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAiAndLogTables(ctx context.Context) error {
	err := schema.Create(ctx, "ai_generations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("campaign_id").Nullable().Constrained().NullOnDelete()
		table.Enum("step", "plan", "segment", "content", "theme", "summary")
		table.SmallInteger("attempt").Default(1)
		table.String("prompt_version").Length(32)
		table.String("model").Length(64)
		table.JSONB("request")
		table.JSONB("response").Nullable()
		table.Integer("input_tokens").Default(0)
		table.Integer("output_tokens").Default(0)
		table.Integer("cache_read_tokens").Default(0)
		table.Integer("cache_write_tokens").Default(0)
		table.Decimal("cost_usd", 10, 6).Default(0)
		table.Integer("latency_ms").Nullable()
		table.Enum("status", "succeeded", "invalid", "failed")
		table.Text("error").Nullable()
		table.Timestamps()

		table.Index("campaign_id", "step")
		table.Index("created_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "campaign_insights", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("campaign_id").Constrained().CascadeOnDelete()
		table.Text("summary")
		table.JSONB("recommendations").Default("[]")
		table.Timestamps()

		table.Index("campaign_id", "created_at")
	})
	if err != nil {
		return err
	}

	if err := createAuditLogs(ctx); err != nil {
		return err
	}

	return createActivityLogs(ctx, time.Now().UTC())
}

// audit_logs is append-only. The app role owns the table, so revoking rights would not
// stop it; the trigger is what rejects UPDATE, DELETE and TRUNCATE...
func createAuditLogs(ctx context.Context) error {
	err := schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.String("entity_type").Length(50)
		table.BigInteger("entity_id")
		table.String("action").Length(50)
		table.Enum("actor", "user", "system", "ai")
		table.JSONB("diff").Default("{}")
		table.Timestamp("created_at").UseCurrent()

		table.Index("entity_type", "entity_id", "created_at")
	})
	if err != nil {
		return err
	}

	return execAll(ctx,
		`create function audit_logs_append_only() returns trigger language plpgsql as $$
		begin
			raise exception 'audit_logs is append-only: % is not allowed', tg_op;
		end;
		$$`,
		`create trigger audit_logs_no_update_delete before update or delete on audit_logs
			for each row execute function audit_logs_append_only()`,
		`create trigger audit_logs_no_truncate before truncate on audit_logs
			for each statement execute function audit_logs_append_only()`,
	)
}

// activity_logs is partitioned by month. The schema builder has no partitioning, so the
// table is raw SQL; the default partition keeps writes working before a month's
// partition exists.
func createActivityLogs(ctx context.Context, now time.Time) error {
	statements := []string{
		`create table activity_logs (
			id bigint generated always as identity,
			campaign_id bigint null references campaigns (id) on delete cascade,
			type varchar(64) not null,
			message text not null,
			properties jsonb not null default '{}',
			actor varchar(16) not null default 'system' check (actor in ('user', 'system', 'ai')),
			created_at timestamp(6) without time zone not null default current_timestamp,
			primary key (id, created_at)
		) partition by range (created_at)`,
		`create index activity_logs_campaign_id_created_at_index on activity_logs (campaign_id, created_at)`,
		`create table activity_logs_default partition of activity_logs default`,
	}

	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	for range 4 {
		next := month.AddDate(0, 1, 0)
		statements = append(statements, fmt.Sprintf(
			"create table activity_logs_%s partition of activity_logs for values from ('%s') to ('%s')",
			month.Format("2006_01"), month.Format(time.DateOnly), next.Format(time.DateOnly),
		))
		month = next
	}

	return execAll(ctx, statements...)
}

func execAll(ctx context.Context, statements ...string) error {
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
