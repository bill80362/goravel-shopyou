package integration

import (
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/app/facades"
	"goravel/tests/testutil"
)

func TestAdminMigrationsCreateExpectedMariaDBSchema(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	for _, table := range []string{
		"admins",
		"admin_sessions",
		"admin_rate_limits",
		"admin_security_events",
	} {
		require.True(t, facades.Schema().HasTable(table), "expected table %q", table)
	}

	var foreignKeyCount int64
	require.NoError(t, database.Select(
		&foreignKeyCount,
		"SELECT COUNT(*) FROM `information_schema`.`REFERENTIAL_CONSTRAINTS` "+
			"WHERE `CONSTRAINT_SCHEMA` = DATABASE()",
	))
	require.Zero(t, foreignKeyCount)
}

func TestAdminSchemaEnforcesUniqueAccount(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	_, err := database.Insert(
		"INSERT INTO `admins` (`account`, `password_hash`, `created_at`, `updated_at`) "+
			"VALUES (?, ?, NOW(), NOW())",
		"shop-admin",
		"hash-one",
	)
	require.NoError(t, err)

	_, err = database.Insert(
		"INSERT INTO `admins` (`account`, `password_hash`, `created_at`, `updated_at`) "+
			"VALUES (?, ?, NOW(), NOW())",
		"shop-admin",
		"hash-two",
	)
	require.Error(t, err, "admin account must be unique")
}

func TestAdminSchemaEnforcesSingleAdminAcrossDifferentAccounts(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	_, err := database.Insert(
		"INSERT INTO `admins` (`account`, `password_hash`, `singleton_key`, `created_at`, `updated_at`) "+
			"VALUES (?, ?, 'only-admin', NOW(), NOW())",
		"first-admin",
		"hash-one",
	)
	require.NoError(t, err)

	_, err = database.Insert(
		"INSERT INTO `admins` (`account`, `password_hash`, `singleton_key`, `created_at`, `updated_at`) "+
			"VALUES (?, ?, 'only-admin', NOW(), NOW())",
		"second-admin",
		"hash-two",
	)
	require.Error(t, err, "different accounts must not create multiple admins")
}

func TestAdminMigrationCanRollbackAndReapply(t *testing.T) {
	testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	migration := findMigration(t, "20261223000000_create_admin_auth_tables")
	require.NoError(t, migration.Down())
	for _, table := range []string{
		"admins",
		"admin_sessions",
		"admin_rate_limits",
		"admin_security_events",
	} {
		require.False(t, facades.Schema().HasTable(table), "expected table %q to be removed", table)
	}

	require.NoError(t, migration.Up())
}
