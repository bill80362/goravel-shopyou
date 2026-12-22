package config

import (
	"github.com/goravel/framework/contracts/database/driver"
	mysqlfacades "github.com/goravel/mysql/facades"
	"goravel/app/facades"
)

func init() {
	config := facades.Config()
	config.Add("database", map[string]any{
		"default": config.Env("DB_CONNECTION", "mariadb"),
		"connections": map[string]any{
			"mariadb": map[string]any{
				"host":     config.Env("DB_HOST"),
				"port":     config.Env("DB_PORT"),
				"database": config.Env("DB_DATABASE"),
				"username": config.Env("DB_USERNAME"),
				"password": config.Env("DB_PASSWORD"),
				"charset":  "utf8mb4",
				"loc":      "Asia/Taipei",
				"singular": false,
				"prefix":   "",
				"via": func() (driver.Driver, error) {
					return mysqlfacades.Mysql("mariadb")
				},
			},
			"mariadb_test": map[string]any{
				"host":     config.Env("DB_TEST_HOST"),
				"port":     config.Env("DB_TEST_PORT"),
				"database": config.Env("DB_TEST_DATABASE"),
				"username": config.Env("DB_TEST_USERNAME"),
				"password": config.Env("DB_TEST_PASSWORD"),
				"charset":  "utf8mb4",
				"loc":      "Asia/Taipei",
				"singular": false,
				"prefix":   "",
				"via": func() (driver.Driver, error) {
					return mysqlfacades.Mysql("mariadb_test")
				},
			},
			"cloud_sql_mysql": map[string]any{
				"dsn":      config.Env("CLOUD_SQL_MYSQL_DSN"),
				"host":     config.Env("CLOUD_SQL_MYSQL_HOST"),
				"port":     config.Env("CLOUD_SQL_MYSQL_PORT", 3306),
				"database": config.Env("CLOUD_SQL_MYSQL_DATABASE"),
				"username": config.Env("CLOUD_SQL_MYSQL_USERNAME"),
				"password": config.Env("CLOUD_SQL_MYSQL_PASSWORD"),
				"charset":  "utf8mb4",
				"loc":      "Asia/Taipei",
				"singular": false,
				"prefix":   "",
				"via": func() (driver.Driver, error) {
					return mysqlfacades.Mysql("cloud_sql_mysql")
				},
			},
		},
		// Pool configuration
		"pool": map[string]any{
			// Sets the maximum number of connections in the idle
			// connection pool.
			//
			// If MaxOpenConns is greater than 0 but less than the new MaxIdleConns,
			// then the new MaxIdleConns will be reduced to match the MaxOpenConns limit.
			//
			// If n <= 0, no idle connections are retained.
			"max_idle_conns": 10,
			// Sets the maximum number of open connections to the database.
			//
			// If MaxIdleConns is greater than 0 and the new MaxOpenConns is less than
			// MaxIdleConns, then MaxIdleConns will be reduced to match the new
			// MaxOpenConns limit.
			//
			// If n <= 0, then there is no limit on the number of open connections.
			"max_open_conns": 100,
			// Sets the maximum amount of time a connection may be idle.
			//
			// Expired connections may be closed lazily before reuse.
			//
			// If d <= 0, connections are not closed due to a connection's idle time.
			// Unit: Second
			"conn_max_idletime": 3600,
			// Sets the maximum amount of time a connection may be reused.
			//
			// Expired connections may be closed lazily before reuse.
			//
			// If d <= 0, connections are not closed due to a connection's age.
			// Unit: Second
			"conn_max_lifetime": 3600,
		},
		// Sets the threshold for slow queries in milliseconds, the slow query will be logged.
		// Unit: Millisecond
		"slow_threshold": 200,
		// Migration Repository Table
		//
		// This table keeps track of all the migrations that have already run for
		// your application. Using this information, we can determine which of
		// the migrations on disk haven't actually been run in the database.
		"migrations": map[string]any{
			"table": "migrations",
		},
	})
}
