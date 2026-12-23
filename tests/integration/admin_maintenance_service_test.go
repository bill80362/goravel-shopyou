package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/repositories"
	"goravel/app/services"
	"goravel/tests/testutil"
)

func TestAdminMaintenanceCreateResetRevokeAndUnlock(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	audit := services.NewAdminSecurityEventService(
		repositories.NewAdminSecurityEventRepository(database),
		func() time.Time { return time.Unix(1700000000, 0).UTC() },
	)
	service := services.NewAdminMaintenanceService(
		database,
		facades.Hash(),
		audit,
		func() time.Time { return time.Unix(1700000000, 0).UTC() },
	)

	admin, err := service.CreateAdmin("  SHOP-ADMIN ", "OldPassword1", "host-operator")
	require.NoError(t, err)
	require.Equal(t, "shop-admin", admin.Account)
	require.NotEqual(t, "OldPassword1", admin.PasswordHash)

	_, err = service.CreateAdmin("shop-admin", "AnotherPassword1", "host-operator")
	require.Error(t, err)

	sessionRepository := repositories.NewAdminSessionRepository(database)
	require.NoError(t, sessionRepository.Create(&models.AdminSession{
		SessionID:    "session-one",
		AdminID:      admin.ID,
		LastActivity: time.Unix(1700000000, 0).UTC(),
		ExpiresAt:    time.Unix(1700001800, 0).UTC(),
	}))

	require.NoError(t, service.ResetPassword("shop-admin", "NewPassword1", "host-operator"))
	updated, err := repositories.NewAdminRepository(database).FindByAccount("shop-admin")
	require.NoError(t, err)
	require.True(t, facades.Hash().Check("NewPassword1", updated.PasswordHash))

	session, err := sessionRepository.FindBySessionID("session-one")
	require.NoError(t, err)
	require.NotNil(t, session.RevokedAt)

	require.NoError(t, service.Unlock("shop-admin", "host-operator"))
}
