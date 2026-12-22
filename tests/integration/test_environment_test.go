package integration

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/app/facades"
	"goravel/tests/testutil"
)

func TestDatabaseIsolation(t *testing.T) {
	t.Setenv("DB_CONNECTION", "mariadb_test")
	t.Setenv("DB_HOST", "mariadb")
	t.Setenv("DB_DATABASE", "shopyou")
	t.Setenv("DB_TEST_HOST", "mariadb-test")
	t.Setenv("DB_TEST_DATABASE", "shopyou_test")

	environment, err := testutil.ReadDatabaseEnvironment()
	require.NoError(t, err)
	require.NotEqual(t, environment.Development.Database, environment.Test.Database)
	require.NotEqual(t, environment.Development.Host, environment.Test.Host)
	require.Equal(t, "shopyou_test", environment.Test.Database)
}

func TestDatabaseIsolationRejectsDevelopmentDefault(t *testing.T) {
	t.Setenv("DB_CONNECTION", "mariadb")
	t.Setenv("DB_HOST", "mariadb")
	t.Setenv("DB_DATABASE", "shopyou")
	t.Setenv("DB_TEST_HOST", "mariadb-test")
	t.Setenv("DB_TEST_DATABASE", "shopyou_test")

	_, err := testutil.ReadDatabaseEnvironment()
	require.ErrorContains(t, err, "DB_CONNECTION=mariadb_test")
}

func TestDatabaseBackendSelectionContract(t *testing.T) {
	envTemplate, err := os.ReadFile("../../.env.example")
	require.NoError(t, err)
	require.Contains(t, string(envTemplate), "DB_CONNECTION=mariadb")
	require.Contains(t, string(envTemplate), "CLOUD_SQL_MYSQL_DSN=")
	require.Contains(t, string(envTemplate), "CLOUD_SQL_MYSQL_INSTANCE=")

	databaseConfig, err := os.ReadFile("../../config/database.go")
	require.NoError(t, err)
	configSource := string(databaseConfig)
	require.True(t, strings.Contains(configSource, `"mariadb"`))
	require.True(t, strings.Contains(configSource, `"mariadb_test"`))
	require.True(t, strings.Contains(configSource, `"cloud_sql_mysql"`))
}

func TestDatabaseIsolationCleanup(t *testing.T) {
	t.Run("truncates test rows on cleanup", func(t *testing.T) {
		database := testutil.OpenTestDatabase(t)
		require.NoError(t, database.Statement(
			"CREATE TABLE IF NOT EXISTS `isolation_cleanup_probe` (`id` BIGINT UNSIGNED PRIMARY KEY)",
		))
		_, err := database.Insert("INSERT INTO `isolation_cleanup_probe` (`id`) VALUES (?)", 1)
		require.NoError(t, err)
	})

	testDatabase := facades.DB().Connection("mariadb_test")
	t.Cleanup(func() {
		require.NoError(t, testDatabase.Statement("DROP TABLE IF EXISTS `isolation_cleanup_probe`"))
	})
	var count int64
	require.NoError(t, testDatabase.Select(
		&count,
		"SELECT COUNT(*) FROM `isolation_cleanup_probe`",
	))
	require.Zero(t, count)
}
