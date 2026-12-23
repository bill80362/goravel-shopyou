package integration

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"goravel/app/repositories"
	"goravel/app/services"
	"goravel/tests/testutil"
)

func TestAdminSecurityEventSanitizesSensitiveMetadata(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	repository := repositories.NewAdminSecurityEventRepository(database)
	service := services.NewAdminSecurityEventService(repository, func() time.Time {
		return time.Unix(1700000000, 0).UTC()
	})

	require.NoError(t, service.Record(
		uint64(1),
		"admin_login",
		"success",
		services.AdminSecurityActor{Type: "admin", ID: "1"},
		map[string]any{
			"password":   "PlainPassword1",
			"hash":       "secret-hash",
			"session_id": "session-secret",
			"cookie":     "cookie-secret",
			"csrf_token": "csrf-secret",
			"outcome":    "allowed",
		},
	))

	events, err := repository.ListByAdminID(1)
	require.NoError(t, err)
	require.Len(t, events, 1)
	serialized := strings.ToLower(events[0].Metadata)
	require.NotContains(t, serialized, "plainpassword1")
	require.NotContains(t, serialized, "secret-hash")
	require.NotContains(t, serialized, "session-secret")
	require.NotContains(t, serialized, "cookie-secret")
	require.NotContains(t, serialized, "csrf-secret")
	require.Contains(t, serialized, "allowed")
}
