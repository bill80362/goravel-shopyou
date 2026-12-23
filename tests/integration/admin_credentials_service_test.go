package integration

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/repositories"
	"goravel/app/services"
	"goravel/tests/testutil"
)

func TestAdminCredentialsLoginLockAndClear(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	adminRepository := repositories.NewAdminRepository(database)
	passwordHash, err := facades.Hash().Make("Abcdefg1")
	require.NoError(t, err)
	admin := &models.Admin{Account: "shop-admin", PasswordHash: passwordHash}
	require.NoError(t, adminRepository.Create(admin))

	rateRepository := repositories.NewAdminRateLimitRepository(database)
	rateLimiter := services.NewAdminRateLimiter(rateRepository, func() time.Time {
		return time.Unix(1700000000, 0).UTC()
	})
	auditRepository := repositories.NewAdminSecurityEventRepository(database)
	audit := services.NewAdminSecurityEventService(auditRepository, func() time.Time {
		return time.Unix(1700000000, 0).UTC()
	})
	service := services.NewAdminCredentialsService(
		database,
		adminRepository,
		rateLimiter,
		facades.Hash(),
		services.AdminCredentialsConfig{
			LoginMaxFailures:  10,
			LoginLockDuration: 15 * time.Minute,
		},
		audit,
		func() time.Time { return time.Unix(1700000000, 0).UTC() },
	)

	authenticated, err := service.Login("  SHOP-ADMIN ", "Abcdefg1", "203.0.113.10")
	require.NoError(t, err)
	require.Equal(t, admin.ID, authenticated.ID)

	for i := 0; i < 10; i++ {
		_, err = service.Login("shop-admin", "WrongPassword1", "203.0.113.11")
		require.Error(t, err)
	}
	_, err = service.Login("shop-admin", "Abcdefg1", "203.0.113.11")
	require.ErrorIs(t, err, services.ErrAdminRateLimited)

	require.NoError(t, rateLimiter.Clear("admin-login:shop-admin:203.0.113.12"))
	_, err = service.Login("shop-admin", "Abcdefg1", "203.0.113.12")
	require.NoError(t, err)

	_, err = service.Login("missing-admin", "Abcdefg1", "203.0.113.13")
	require.ErrorIs(t, err, services.ErrInvalidAdminCredentials)
	require.False(t, strings.Contains(strings.ToLower(err.Error()), "missing"))

	var eventCount int64
	require.NoError(t, database.Select(
		&eventCount,
		"SELECT COUNT(*) FROM `admin_security_events` "+
			"WHERE `event` IN ('admin_login_failed', 'admin_login_locked')",
	))
	require.Greater(t, eventCount, int64(1), "failed login and lock events must be audited")
}
