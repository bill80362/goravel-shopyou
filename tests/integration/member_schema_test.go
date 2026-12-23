package integration

import (
	"errors"
	"testing"

	"github.com/goravel/framework/contracts/database/db"
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/stretchr/testify/require"

	"goravel/app/facades"
	"goravel/bootstrap"
	"goravel/tests/testutil"
)

func TestMemberMigrationsCreateExpectedMariaDBSchema(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	memberTables := []string{
		"members",
		"member_identities",
		"member_tokens",
		"member_sessions",
		"member_rate_limits",
		"member_security_events",
	}
	for _, table := range memberTables {
		require.True(t, facades.Schema().HasTable(table), "expected table %q", table)
	}

	var foreignKeyCount int64
	require.NoError(t, database.Select(
		&foreignKeyCount,
		"SELECT COUNT(*) FROM `information_schema`.`REFERENTIAL_CONSTRAINTS` "+
			"WHERE `CONSTRAINT_SCHEMA` = DATABASE()",
	))
	require.Zero(t, foreignKeyCount)
	requireColumnIsNullable(t, database, "members", "verified_email")
	requireColumnIsNullable(t, database, "members", "password_hash")
}

func TestMemberSchemaEnforcesSafeUniqueness(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	_, err := database.Insert(
		"INSERT INTO `members` (`email`, `name`, `created_at`, `updated_at`) VALUES (?, ?, NOW(), NOW())",
		"first@example.test",
		"First",
	)
	require.NoError(t, err)
	_, err = database.Insert(
		"INSERT INTO `members` (`email`, `name`, `created_at`, `updated_at`) VALUES (?, ?, NOW(), NOW())",
		"second@example.test",
		"Second",
	)
	require.NoError(t, err, "unverified members may share a null verified_email")

	_, err = database.Update(
		"UPDATE `members` SET `verified_email` = ? WHERE `email` = ?",
		"verified@example.test",
		"first@example.test",
	)
	require.NoError(t, err)
	_, err = database.Update(
		"UPDATE `members` SET `verified_email` = ? WHERE `email` = ?",
		"verified@example.test",
		"second@example.test",
	)
	require.Error(t, err, "verified_email must be unique under concurrent verification")

	_, err = database.Insert(
		"INSERT INTO `member_identities` (`member_id`, `provider`, `provider_subject`, `created_at`, `updated_at`) " +
			"VALUES (1, 'line', 'line-subject', NOW(), NOW())",
	)
	require.NoError(t, err)
	_, err = database.Insert(
		"INSERT INTO `member_identities` (`member_id`, `provider`, `provider_subject`, `created_at`, `updated_at`) " +
			"VALUES (2, 'line', 'line-subject', NOW(), NOW())",
	)
	require.Error(t, err)

	_, err = database.Insert(
		"INSERT INTO `member_tokens` (`member_id`, `purpose`, `token_hash`, `expires_at`, `created_at`) "+
			"VALUES (1, 'email_verification', ?, DATE_ADD(NOW(), INTERVAL 1 HOUR), NOW())",
		"token-hash",
	)
	require.NoError(t, err)
	_, err = database.Insert(
		"INSERT INTO `member_tokens` (`member_id`, `purpose`, `token_hash`, `expires_at`, `created_at`) "+
			"VALUES (2, 'password_reset', ?, DATE_ADD(NOW(), INTERVAL 1 HOUR), NOW())",
		"token-hash",
	)
	require.Error(t, err)
}

func TestMemberSchemaTransactionRollback(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	rollback := errors.New("force member rollback")

	err := database.Transaction(func(transaction db.Tx) error {
		_, err := transaction.Insert(
			"INSERT INTO `members` (`email`, `name`, `created_at`, `updated_at`) " +
				"VALUES ('transaction@example.test', 'Transaction', NOW(), NOW())",
		)
		require.NoError(t, err)
		_, err = transaction.Insert(
			"INSERT INTO `member_identities` (`member_id`, `provider`, `provider_subject`, `created_at`, `updated_at`) " +
				"VALUES (1, 'line', 'transaction-subject', NOW(), NOW())",
		)
		require.NoError(t, err)
		return rollback
	})
	require.ErrorIs(t, err, rollback)

	for _, table := range []string{"members", "member_identities"} {
		var count int64
		require.NoError(t, database.Select(&count, "SELECT COUNT(*) FROM `"+table+"`"))
		require.Zero(t, count, "table %s must not retain partial state", table)
	}
}

func TestMemberMigrationCanRollbackAndReapply(t *testing.T) {
	testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	migration := findMigration(t, "20261223000000_create_member_auth_tables")
	require.NoError(t, migration.Down())
	for _, table := range []string{
		"members",
		"member_identities",
		"member_tokens",
		"member_sessions",
		"member_rate_limits",
		"member_security_events",
	} {
		require.False(t, facades.Schema().HasTable(table), "expected table %q to be removed", table)
	}

	require.NoError(t, migration.Up())
}

func requireColumnIsNullable(t *testing.T, database db.DB, table string, column string) {
	t.Helper()

	var nullable string
	require.NoError(t, database.Select(
		&nullable,
		"SELECT `IS_NULLABLE` FROM `information_schema`.`COLUMNS` "+
			"WHERE `TABLE_SCHEMA` = DATABASE() AND `TABLE_NAME` = ? AND `COLUMN_NAME` = ?",
		table,
		column,
	))
	require.Equal(t, "YES", nullable)
}

func findMigration(t *testing.T, signature string) schema.Migration {
	t.Helper()

	for _, migration := range bootstrap.Migrations() {
		if migration.Signature() == signature {
			return migration
		}
	}
	t.Fatalf("migration %q is not registered", signature)
	return nil
}
