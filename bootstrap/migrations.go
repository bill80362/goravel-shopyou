package bootstrap

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/database/migrations"
)

func Migrations() []schema.Migration {
	return []schema.Migration{
		&migrations.M20210101000001CreateJobsTable{},
		&migrations.M20261222000000CreateInfrastructureTables{},
		&migrations.M20261223000000CreateMemberAuthTables{},
		&migrations.M20261223000000CreateAdminAuthTables{},
		&migrations.M20261223000001AddAdminSingletonKey{},
	}
}
