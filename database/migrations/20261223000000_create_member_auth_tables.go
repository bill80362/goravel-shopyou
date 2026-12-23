package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20261223000000CreateMemberAuthTables struct{}

func (r *M20261223000000CreateMemberAuthTables) Signature() string {
	return "20261223000000_create_member_auth_tables"
}

func (r *M20261223000000CreateMemberAuthTables) Up() error {
	if !facades.Schema().HasTable("members") {
		if err := facades.Schema().Create("members", func(table schema.Blueprint) {
			table.ID()
			table.String("email", 254)
			table.String("verified_email", 254).Nullable()
			table.String("password_hash", 255).Nullable()
			table.String("name", 100)
			table.String("phone", 30).Nullable()
			table.Date("birthday").Nullable()
			table.String("gender", 20).Nullable()
			table.DateTimeTz("email_verified_at").Nullable()
			table.DateTimeTz("disabled_at").Nullable()
			table.DateTimeTz("anonymized_at").Nullable()
			table.DateTimeTz("created_at").UseCurrent()
			table.DateTimeTz("updated_at").UseCurrent()
			table.Unique("verified_email")
			table.Index("email")
			table.Index("disabled_at")
		}); err != nil {
			return err
		}
	}

	if !facades.Schema().HasTable("member_identities") {
		if err := facades.Schema().Create("member_identities", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("member_id")
			table.String("provider", 30)
			table.String("provider_subject", 191)
			table.DateTimeTz("created_at").UseCurrent()
			table.DateTimeTz("updated_at").UseCurrent()
			table.Unique("provider", "provider_subject")
			table.Index("member_id")
		}); err != nil {
			return err
		}
	}

	if !facades.Schema().HasTable("member_tokens") {
		if err := facades.Schema().Create("member_tokens", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("member_id")
			table.String("purpose", 40)
			table.String("token_hash", 64)
			table.LongText("payload").Nullable()
			table.DateTimeTz("expires_at")
			table.DateTimeTz("consumed_at").Nullable()
			table.DateTimeTz("created_at").UseCurrent()
			table.Unique("token_hash")
			table.Index("member_id", "purpose")
		}); err != nil {
			return err
		}
	}

	if !facades.Schema().HasTable("member_sessions") {
		if err := facades.Schema().Create("member_sessions", func(table schema.Blueprint) {
			table.ID()
			table.String("session_id", 255)
			table.UnsignedBigInteger("member_id")
			table.Boolean("remember").Default(false)
			table.DateTimeTz("last_activity")
			table.DateTimeTz("expires_at")
			table.DateTimeTz("revoked_at").Nullable()
			table.DateTimeTz("created_at").UseCurrent()
			table.Unique("session_id")
			table.Index("member_id")
			table.Index("expires_at")
		}); err != nil {
			return err
		}
	}

	if !facades.Schema().HasTable("member_rate_limits") {
		if err := facades.Schema().Create("member_rate_limits", func(table schema.Blueprint) {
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

	if !facades.Schema().HasTable("member_security_events") {
		if err := facades.Schema().Create("member_security_events", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("member_id").Nullable()
			table.String("actor_type", 30)
			table.String("actor_id", 191).Nullable()
			table.String("event", 80)
			table.String("result", 20)
			table.Json("metadata").Nullable()
			table.DateTimeTz("occurred_at").UseCurrent()
			table.Index("member_id")
			table.Index("event")
			table.Index("occurred_at")
		}); err != nil {
			return err
		}
	}

	return nil
}

func (r *M20261223000000CreateMemberAuthTables) Down() error {
	for _, table := range []string{
		"member_security_events",
		"member_rate_limits",
		"member_sessions",
		"member_tokens",
		"member_identities",
		"members",
	} {
		if err := facades.Schema().DropIfExists(table); err != nil {
			return err
		}
	}

	return nil
}
