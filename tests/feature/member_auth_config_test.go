package feature

import (
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/app/facades"
)

func TestMemberAuthConfigurationDefaults(t *testing.T) {
	config := facades.Config()

	require.Equal(t, 120, config.GetInt("member_auth.session_idle_minutes"))
	require.Equal(t, 30, config.GetInt("member_auth.remember_days"))
	require.Equal(t, 24, config.GetInt("member_auth.email_verification_ttl_hours"))
	require.Equal(t, 60, config.GetInt("member_auth.password_reset_ttl_minutes"))
	require.Equal(t, 5, config.GetInt("member_auth.register_hourly_limit"))
	require.Equal(t, 60, config.GetInt("member_auth.verification_cooldown_seconds"))
	require.Equal(t, 5, config.GetInt("member_auth.verification_daily_limit"))
	require.Equal(t, 10, config.GetInt("member_auth.login_max_failures"))
	require.Equal(t, 15, config.GetInt("member_auth.login_lock_minutes"))
	require.False(t, config.GetBool("member_auth.recaptcha.licensed"))
	require.Empty(t, config.GetString("member_auth.recaptcha.site_key"))
	require.Empty(t, config.GetString("member_auth.recaptcha.secret_key"))
	require.False(t, config.GetBool("member_auth.recaptcha.register_enabled"))
	require.False(t, config.GetBool("member_auth.recaptcha.login_enabled"))
	require.Equal(t, "0.5", config.GetString("member_auth.recaptcha.register_threshold"))
	require.Equal(t, "0.5", config.GetString("member_auth.recaptcha.login_threshold"))
}
