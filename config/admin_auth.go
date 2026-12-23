package config

import "goravel/app/facades"

func init() {
	config := facades.Config()
	config.Add("admin_auth", map[string]any{
		"session_idle_minutes": config.Env("ADMIN_SESSION_IDLE_MINUTES", 30),
		"login_max_failures":   config.Env("ADMIN_LOGIN_MAX_FAILURES", 10),
		"login_lock_minutes":   config.Env("ADMIN_LOGIN_LOCK_MINUTES", 15),
	})
}
