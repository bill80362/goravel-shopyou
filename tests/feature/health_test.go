package feature

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/app/facades"
	"goravel/app/http/controllers"
	"goravel/tests"
)

func TestHealthReturnsHealthyDatabase(t *testing.T) {
	response, err := (&tests.TestCase{}).Http(t).Get("/health")
	require.NoError(t, err)
	response.AssertOk().AssertExactJson(map[string]any{
		"status":   "ok",
		"database": "ok",
	})
}

func TestHealthReturnsUnavailableWithoutSecrets(t *testing.T) {
	privateText := "database password=do-not-leak"
	controller := controllers.NewHealthController(failingHealthChecker{err: errors.New(privateText)})
	facades.Route().Get("/test-health-unavailable", controller.Show)

	response, err := (&tests.TestCase{}).Http(t).Get("/test-health-unavailable")
	require.NoError(t, err)
	response.AssertServiceUnavailable().AssertExactJson(map[string]any{
		"status":   "unhealthy",
		"database": "error",
	})
	response.AssertDontSee([]string{privateText})
}

type failingHealthChecker struct {
	err error
}

func (r failingHealthChecker) Check(context.Context) error {
	return r.err
}
