package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20261222000000CreateInfrastructureTables struct{}

func (r *M20261222000000CreateInfrastructureTables) Signature() string {
	return "20261222000000_create_infrastructure_tables"
}

func (r *M20261222000000CreateInfrastructureTables) Up() error {
	if !facades.Schema().HasTable("cache") {
		if err := facades.Schema().Create("cache", func(table schema.Blueprint) {
			table.String("key", 255)
			table.MediumText("value")
			table.Integer("expiration")
			table.Primary("key")
		}); err != nil {
			return err
		}
	}

	if !facades.Schema().HasTable("sessions") {
		if err := facades.Schema().Create("sessions", func(table schema.Blueprint) {
			table.String("id", 255)
			table.LongText("payload")
			table.Integer("last_activity")
			table.Primary("id")
		}); err != nil {
			return err
		}
	}

	if !facades.Schema().HasTable("infrastructure_compatibility") {
		if err := facades.Schema().Create("infrastructure_compatibility", func(table schema.Blueprint) {
			table.ID()
			table.String("key_name", 191)
			table.Json("payload")
			table.Unique("key_name")
		}); err != nil {
			return err
		}
	}

	return nil
}

func (r *M20261222000000CreateInfrastructureTables) Down() error {
	for _, table := range []string{"infrastructure_compatibility", "sessions", "cache"} {
		if err := facades.Schema().DropIfExists(table); err != nil {
			return err
		}
	}

	return nil
}
