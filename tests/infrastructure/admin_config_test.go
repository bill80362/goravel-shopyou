package infrastructure

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/app/facades"
	"goravel/bootstrap"
)

func TestAdminAuthInfrastructureDefaultsAndSecretPlaceholders(t *testing.T) {
	bootstrap.Boot()
	require.Equal(t, 30, facades.Config().GetInt("admin_auth.session_idle_minutes"))
	require.Equal(t, 10, facades.Config().GetInt("admin_auth.login_max_failures"))
	require.Equal(t, 15, facades.Config().GetInt("admin_auth.login_lock_minutes"))

	envExample, err := os.ReadFile("../../.env.example")
	require.NoError(t, err)
	envText := string(envExample)
	require.Contains(t, envText, "ADMIN_SESSION_IDLE_MINUTES=30")
	require.Contains(t, envText, "ADMIN_LOGIN_MAX_FAILURES=10")
	require.Contains(t, envText, "ADMIN_LOGIN_LOCK_MINUTES=15")
	require.False(t, strings.Contains(strings.ToLower(envText), "admin_account="))
	require.False(t, strings.Contains(strings.ToLower(envText), "admin_password="))

	readme, err := os.ReadFile("../../README.md")
	require.NoError(t, err)
	readmeText := string(readme)
	require.Contains(t, readmeText, "go run . artisan admin:create")
	require.Contains(t, readmeText, "go run . artisan admin:reset-password")
	require.Contains(t, readmeText, "go run . artisan admin:unlock")
	require.NotContains(t, strings.ToLower(readmeText), "預設管理員密碼")
}
