package testutil

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/goravel/framework/contracts/database/db"

	"goravel/app/facades"
	"goravel/bootstrap"
)

type ConnectionEnvironment struct {
	Host     string
	Port     string
	Database string
	Username string
	Password string
}

type DatabaseEnvironment struct {
	Development ConnectionEnvironment
	Test        ConnectionEnvironment
}

var bootOnce sync.Once

func ReadDatabaseEnvironment() (DatabaseEnvironment, error) {
	if os.Getenv("DB_CONNECTION") != "mariadb_test" {
		return DatabaseEnvironment{}, fmt.Errorf("tests require DB_CONNECTION=mariadb_test")
	}

	environment := DatabaseEnvironment{
		Development: ConnectionEnvironment{
			Host:     os.Getenv("DB_HOST"),
			Port:     os.Getenv("DB_PORT"),
			Database: os.Getenv("DB_DATABASE"),
			Username: os.Getenv("DB_USERNAME"),
			Password: os.Getenv("DB_PASSWORD"),
		},
		Test: ConnectionEnvironment{
			Host:     os.Getenv("DB_TEST_HOST"),
			Port:     os.Getenv("DB_TEST_PORT"),
			Database: os.Getenv("DB_TEST_DATABASE"),
			Username: os.Getenv("DB_TEST_USERNAME"),
			Password: os.Getenv("DB_TEST_PASSWORD"),
		},
	}

	if environment.Development.Host == "" || environment.Development.Database == "" {
		return DatabaseEnvironment{}, fmt.Errorf("development database environment is incomplete")
	}
	if environment.Test.Host == "" || environment.Test.Database == "" {
		return DatabaseEnvironment{}, fmt.Errorf("test database environment is incomplete")
	}
	if environment.Development.Host == environment.Test.Host {
		return DatabaseEnvironment{}, fmt.Errorf("development and test database hosts must differ")
	}
	if environment.Development.Database == environment.Test.Database {
		return DatabaseEnvironment{}, fmt.Errorf("development and test database names must differ")
	}
	if !strings.HasSuffix(environment.Test.Database, "_test") {
		return DatabaseEnvironment{}, fmt.Errorf("test database name %q must end in _test", environment.Test.Database)
	}

	return environment, nil
}

func OpenTestDatabase(t testing.TB) db.DB {
	t.Helper()

	environment, err := ReadDatabaseEnvironment()
	if err != nil {
		t.Fatalf("test database isolation check failed: %v", err)
	}
	if environment.Development.Database == environment.Test.Database {
		t.Fatal("refusing to open a test connection that targets the development database")
	}

	bootOnce.Do(func() {
		bootstrap.Boot()
	})

	database := facades.DB().Connection("mariadb_test")
	t.Cleanup(func() {
		truncateTestTables(t, database)
	})

	return database
}

func truncateTestTables(t testing.TB, database db.DB) {
	t.Helper()

	var tables []struct {
		Name string `db:"table_name"`
	}
	err := database.Select(
		&tables,
		"SELECT `TABLE_NAME` AS `table_name` FROM `information_schema`.`TABLES` "+
			"WHERE `TABLE_SCHEMA` = DATABASE() AND `TABLE_TYPE` = 'BASE TABLE' AND `TABLE_NAME` <> 'migrations'",
	)
	if err != nil {
		t.Errorf("failed to list test database tables: %v", err)
		return
	}

	for _, table := range tables {
		identifier := strings.ReplaceAll(table.Name, "`", "``")
		if err := database.Statement("TRUNCATE TABLE `" + identifier + "`"); err != nil {
			t.Errorf("failed to truncate test table %q: %v", table.Name, err)
		}
	}
}
