package config

import "goravel/app/facades"

func init() {
	config := facades.Config()
	config.Add("member_auth", map[string]any{
		"session_idle_minutes":          config.Env("MEMBER_SESSION_IDLE_MINUTES", 120),
		"remember_days":                 config.Env("MEMBER_REMEMBER_DAYS", 30),
		"email_verification_ttl_hours":  config.Env("MEMBER_EMAIL_VERIFICATION_TTL_HOURS", 24),
		"password_reset_ttl_minutes":    config.Env("MEMBER_PASSWORD_RESET_TTL_MINUTES", 60),
		"register_hourly_limit":         config.Env("MEMBER_REGISTER_HOURLY_LIMIT", 5),
		"verification_cooldown_seconds": config.Env("MEMBER_VERIFICATION_COOLDOWN_SECONDS", 60),
		"verification_daily_limit":      config.Env("MEMBER_VERIFICATION_DAILY_LIMIT", 5),
		"login_max_failures":            config.Env("MEMBER_LOGIN_MAX_FAILURES", 10),
		"login_lock_minutes":            config.Env("MEMBER_LOGIN_LOCK_MINUTES", 15),
		"recaptcha": map[string]any{
			"licensed":           config.EnvBool("RECAPTCHA_LICENSED", false),
			"site_key":           config.EnvString("RECAPTCHA_SITE_KEY", ""),
			"secret_key":         config.EnvString("RECAPTCHA_SECRET_KEY", ""),
			"register_enabled":   config.EnvBool("RECAPTCHA_REGISTER_ENABLED", false),
			"login_enabled":      config.EnvBool("RECAPTCHA_LOGIN_ENABLED", false),
			"register_threshold": config.EnvString("RECAPTCHA_REGISTER_THRESHOLD", "0.5"),
			"login_threshold":    config.EnvString("RECAPTCHA_LOGIN_THRESHOLD", "0.5"),
			"endpoint": config.EnvString(
				"RECAPTCHA_ENDPOINT",
				"https://www.google.com/recaptcha/api/siteverify",
			),
			"timeout_seconds": config.Env("RECAPTCHA_TIMEOUT_SECONDS", 3),
		},
		"line_login": map[string]any{
			"channel_id":      config.EnvString("LINE_LOGIN_CHANNEL_ID", ""),
			"channel_secret":  config.EnvString("LINE_LOGIN_CHANNEL_SECRET", ""),
			"callback_url":    config.EnvString("LINE_LOGIN_CALLBACK_URL", "http://localhost:3000/line/callback"),
			"authorize_url":   config.EnvString("LINE_LOGIN_AUTHORIZE_URL", "https://access.line.me/oauth2/v2.1/authorize"),
			"token_url":       config.EnvString("LINE_LOGIN_TOKEN_URL", "https://api.line.me/oauth2/v2.1/token"),
			"verify_url":      config.EnvString("LINE_LOGIN_VERIFY_URL", "https://api.line.me/oauth2/v2.1/verify"),
			"timeout_seconds": config.Env("LINE_LOGIN_TIMEOUT_SECONDS", 5),
		},
	})
}
