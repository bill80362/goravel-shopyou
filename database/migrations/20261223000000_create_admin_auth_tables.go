package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20261223000000CreateAdminAuthTables struct{}

func (r *M20261223000000CreateAdminAuthTables) Signature() string {
	return "20261223000000_create_admin_auth_tables"
}

func (r *M20261223000000CreateAdminAuthTables) Up() error {
	if !facades.Schema().HasTable("admins") {
		if err := facades.Schema().Create("admins", func(table schema.Blueprint) {
			table.ID()
			table.String("account", 191)
			table.String("password_hash", 255)
			table.String("singleton_key", 32).Default("only-admin")
			table.DateTimeTz("created_at").UseCurrent()
			table.DateTimeTz("updated_at").UseCurrent()
			table.Unique("account")
			table.Unique("singleton_key")
		}); err != nil {
			return err
		}
	}

	if !facades.Schema().HasTable("admin_sessions") {
		if err := facades.Schema().Create("admin_sessions", func(table schema.Blueprint) {
			table.ID()
			table.String("session_id", 255)
			table.UnsignedBigInteger("admin_id")
			table.DateTimeTz("last_activity")
			table.DateTimeTz("expires_at")
			table.DateTimeTz("revoked_at").Nullable()
			table.DateTimeTz("created_at").UseCurrent()
			table.Unique("session_id")
			table.Index("admin_id")
			table.Index("expires_at")
		}); err != nil {
			return err
		}
	}

	if !facades.Schema().HasTable("admin_rate_limits") {
		if err := facades.Schema().Create("admin_rate_limits", func(table schema.Blueprint) {
			table.ID()
			table.String("key_hash", 64)
			table.UnsignedInteger("attempts").Default(0)
			table.DateTimeTz("window_started_at")
			table.DateTimeTz("window_ends_at")
			table.DateTimeTz("locked_until").Nullable()
			table.DateTimeTz("updated_at").UseCurrent()
			table.Unique("key_hash")
			table.Index("window_ends_at")
			table.Index("locked_until")
		}); err != nil {
			return err
		}
	}

	if !facades.Schema().HasTable("admin_security_events") {
		if err := facades.Schema().Create("admin_security_events", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("admin_id").Nullable()
			table.String("actor_type", 30)
			table.String("actor_id", 191).Nullable()
			table.String("event", 80)
			table.String("result", 20)
			table.Json("metadata").Nullable()
			table.DateTimeTz("occurred_at").UseCurrent()
			table.Index("admin_id")
			table.Index("event")
			table.Index("occurred_at")
		}); err != nil {
			return err
		}
	}

	return nil
}

func (r *M20261223000000CreateAdminAuthTables) Down() error {
	for _, table := range []string{
		"admin_security_events",
		"admin_rate_limits",
		"admin_sessions",
		"admins",
	} {
		if err := facades.Schema().DropIfExists(table); err != nil {
			return err
		}
	}

	return nil
}
