package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Users sign in, and each one holds the permissions the admin gave them (ADR-0012).
// The first user is the admin; the partial unique index allows exactly one, so two
// first-run setups racing each other cannot both create one. Users are deactivated,
// never deleted, because audit_logs is append-only and keeps their IDs.
func addUserAccess(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("is_admin").Default(false)
		table.JSONB("permissions").Default("[]")
		table.Boolean("must_change_password").Default(false)
		table.Timestamp("password_expires_at").Nullable()
		table.Text("two_factor_secret").Nullable()
		table.Text("two_factor_recovery_codes").Nullable()
		table.Timestamp("two_factor_confirmed_at").Nullable()
		table.BigInteger("two_factor_last_step").Nullable()
		table.Timestamp("last_login_at").Nullable()
		table.Timestamp("deactivated_at").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.BigInteger("user_id").Nullable()
	})
	if err != nil {
		return err
	}

	return execAll(ctx,
		`create unique index users_single_admin on users ((true)) where is_admin`,
		`create index audit_logs_user_id on audit_logs (user_id)`,
	)
}
