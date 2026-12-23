package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"goravel/app/models"
	"goravel/app/repositories"
	"goravel/app/services"
	"goravel/tests/testutil"
)

func TestMemberSessionServiceEnforcesIdleAndRememberPolicies(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 5, 9, 0, 0, 0, time.UTC)
	repository := repositories.NewMemberSessionRepository(database)
	service := services.NewMemberSessionService(
		repository,
		services.MemberSessionConfig{
			IdleTimeout:     2 * time.Hour,
			RememberTimeout: 30 * 24 * time.Hour,
		},
		func() time.Time { return now },
	)

	normal, err := service.Start(1, "normal-session", false)
	require.NoError(t, err)
	require.Equal(t, now.Add(2*time.Hour), normal.ExpiresAt)
	remembered, err := service.Start(2, "remember-session", true)
	require.NoError(t, err)
	require.Equal(t, now.Add(30*24*time.Hour), remembered.ExpiresAt)

	now = now.Add(time.Hour)
	touched, err := service.Touch("normal-session")
	require.NoError(t, err)
	require.Equal(t, now.Add(2*time.Hour), touched.ExpiresAt)
	now = now.Add(3 * time.Hour)
	_, err = service.Resolve("normal-session")
	require.ErrorIs(t, err, services.ErrMemberSessionExpired)
	remembered, err = service.Resolve("remember-session")
	require.NoError(t, err)
	require.EqualValues(t, 2, remembered.MemberID)
}

func TestMemberSessionServiceLogsOutAndRevokesOtherSessions(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 5, 12, 0, 0, 0, time.UTC)
	repository := repositories.NewMemberSessionRepository(database)
	service := services.NewMemberSessionService(
		repository,
		services.MemberSessionConfig{
			IdleTimeout:     2 * time.Hour,
			RememberTimeout: 30 * 24 * time.Hour,
		},
		func() time.Time { return now },
	)

	_, err := service.Start(7, "current", false)
	require.NoError(t, err)
	_, err = service.Start(7, "other", false)
	require.NoError(t, err)
	require.NoError(t, service.RevokeOtherSessions(7, "current"))
	_, err = service.Resolve("other")
	require.ErrorIs(t, err, services.ErrMemberSessionRevoked)
	_, err = service.Resolve("current")
	require.NoError(t, err)

	require.NoError(t, service.Logout("current"))
	_, err = service.Resolve("current")
	require.ErrorIs(t, err, services.ErrMemberSessionRevoked)
}

func TestMemberSessionTouchFailsWhenRevocationWinsTheRace(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 10, 11, 0, 0, 0, time.UTC)
	repository := repositories.NewMemberSessionRepository(database)
	require.NoError(t, repository.Create(&models.MemberSession{
		SessionID:    "race-session",
		MemberID:     1,
		LastActivity: now,
		ExpiresAt:    now.Add(2 * time.Hour),
		CreatedAt:    now,
	}))
	require.NoError(t, repository.Revoke("race-session", now))

	updated, err := repository.Touch("race-session", now.Add(time.Minute), now.Add(3*time.Hour))
	require.NoError(t, err)
	require.False(t, updated)
}
