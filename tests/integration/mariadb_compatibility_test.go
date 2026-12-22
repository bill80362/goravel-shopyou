package integration

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/goravel/framework/contracts/database/db"
	"github.com/stretchr/testify/require"

	"goravel/app/facades"
	databasecache "goravel/app/storage/database/cache"
	databasesession "goravel/app/storage/database/session"
	"goravel/bootstrap"
	"goravel/tests/testutil"
)

func TestMigrationsAreIdempotent(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	migrateTestDatabase(t)

	require.NoError(t, database.Select(
		&struct {
			Count int64 `db:"count"`
		}{},
		"SELECT COUNT(*) AS `count` FROM `information_schema`.`TABLES` "+
			"WHERE `TABLE_SCHEMA` = DATABASE() AND `TABLE_NAME` IN ('cache', 'jobs', 'sessions')",
	))
	for _, table := range []string{"cache", "jobs", "sessions", "infrastructure_compatibility"} {
		require.True(t, facades.Schema().HasTable(table), "expected table %q", table)
	}
}

func TestJSONRoundTrip(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	payload := map[string]any{"currency": "TWD", "enabled": true}
	encoded, err := json.Marshal(payload)
	require.NoError(t, err)
	_, err = database.Insert(
		"INSERT INTO `infrastructure_compatibility` (`key_name`, `payload`) VALUES (?, ?)",
		"json-round-trip",
		encoded,
	)
	require.NoError(t, err)

	var row struct {
		Payload string `db:"payload"`
	}
	require.NoError(t, database.Select(
		&row,
		"SELECT `payload` FROM `infrastructure_compatibility` WHERE `key_name` = ?",
		"json-round-trip",
	))
	var actual map[string]any
	require.NoError(t, json.Unmarshal([]byte(row.Payload), &actual))
	require.Equal(t, payload, actual)
}

func TestCacheQueueAndSessionTables(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	cacheDriver := databasecache.New(database, facades.Log())
	require.NoError(t, cacheDriver.Put("cache.compatibility", map[string]any{"ok": true}, time.Minute))
	require.Equal(t, map[string]any{"ok": true}, cacheDriver.Get("cache.compatibility"))

	_, err := database.Insert(
		"INSERT INTO `jobs` (`queue`, `payload`, `attempts`, `available_at`) VALUES (?, ?, ?, ?)",
		"default",
		`{"job":"compatibility"}`,
		0,
		time.Now(),
	)
	require.NoError(t, err)
	var jobCount int64
	require.NoError(t, database.Select(&jobCount, "SELECT COUNT(*) FROM `jobs`"))
	require.EqualValues(t, 1, jobCount)

	sessionDriver := databasesession.New(database)
	require.NoError(t, sessionDriver.Write("compatibility-session", `{"locale":"zh_TW"}`))
	sessionPayload, err := sessionDriver.Read("compatibility-session")
	require.NoError(t, err)
	require.JSONEq(t, `{"locale":"zh_TW"}`, sessionPayload)
}

func TestCacheLockCallbackReleasesOwnership(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	cacheDriver := databasecache.New(database, facades.Log())

	called := false
	require.True(t, cacheDriver.Lock("callback-release").Get(func() {
		called = true
	}))
	require.True(t, called)
	require.True(t, cacheDriver.Lock("callback-release").Get())
}

func TestCacheLockWithoutDurationDoesNotExpire(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	cacheDriver := databasecache.New(database, facades.Log())

	lock := cacheDriver.Lock("no-expiration")
	require.True(t, lock.Get())
	t.Cleanup(func() {
		lock.Release()
	})

	var expiration int64
	require.NoError(t, database.Select(
		&expiration,
		"SELECT `expiration` FROM `cache` WHERE `key` = ?",
		"lock:no-expiration",
	))
	require.Zero(t, expiration)
}

func TestSessionMissingReadIsEmpty(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	payload, err := databasesession.New(database).Read("missing-session")
	require.NoError(t, err)
	require.Empty(t, payload)
}

func TestTransactionRollback(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	rollback := errors.New("force rollback")

	err := database.Transaction(func(transaction db.Tx) error {
		_, insertErr := transaction.Insert(
			"INSERT INTO `infrastructure_compatibility` (`key_name`, `payload`) VALUES (?, ?)",
			"rolled-back",
			`{}`,
		)
		require.NoError(t, insertErr)
		return rollback
	})
	require.ErrorIs(t, err, rollback)

	var count int64
	require.NoError(t, database.Select(
		&count,
		"SELECT COUNT(*) FROM `infrastructure_compatibility` WHERE `key_name` = ?",
		"rolled-back",
	))
	require.Zero(t, count)
}

func TestUniqueConstraintError(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	_, err := database.Insert(
		"INSERT INTO `infrastructure_compatibility` (`key_name`, `payload`) VALUES (?, ?)",
		"unique-key",
		`{}`,
	)
	require.NoError(t, err)
	_, err = database.Insert(
		"INSERT INTO `infrastructure_compatibility` (`key_name`, `payload`) VALUES (?, ?)",
		"unique-key",
		`{}`,
	)
	require.Error(t, err)
}

func migrateTestDatabase(t *testing.T) {
	t.Helper()
	facades.Schema().SetConnection("mariadb_test")
	for _, migration := range bootstrap.Migrations() {
		require.NoError(t, migration.Up())
	}
}
