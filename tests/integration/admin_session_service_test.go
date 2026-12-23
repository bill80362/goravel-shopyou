package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"goravel/app/repositories"
	"goravel/app/services"
	"goravel/tests/testutil"
)

func TestAdminSessionSlidingExpiryAndRevoke(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	now := time.Unix(1700000000, 0).UTC()
	repository := repositories.NewAdminSessionRepository(database)
	service := services.NewAdminSessionService(
		repository,
		30*time.Minute,
		func() time.Time { return now },
	)

	session, err := service.Start(1, "admin-session-one")
	require.NoError(t, err)
	require.True(t, session.ExpiresAt.After(now))

	resolved, err := service.Resolve("admin-session-one")
	require.NoError(t, err)
	require.Equal(t, uint64(1), resolved.AdminID)

	now = now.Add(time.Minute)
	touched, err := service.Touch("admin-session-one")
	require.NoError(t, err)
	require.True(t, touched.ExpiresAt.After(now))

	require.NoError(t, service.Logout("admin-session-one"))
	_, err = service.Resolve("admin-session-one")
	require.ErrorIs(t, err, services.ErrAdminSessionRevoked)
}
