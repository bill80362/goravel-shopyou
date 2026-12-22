package tests

import (
	"os"

	"github.com/goravel/framework/testing"

	"goravel/bootstrap"
)

func init() {
	if os.Getenv("DB_CONNECTION") != "mariadb_test" {
		panic("feature tests require DB_CONNECTION=mariadb_test")
	}
	bootstrap.Boot()
}

type TestCase struct {
	testing.TestCase
}
