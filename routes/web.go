package routes

import (
	"net/http"
	"strconv"
	"time"

	"goravel/app/facades"
	"goravel/app/http/controllers"
	membermiddleware "goravel/app/http/middleware"
	"goravel/app/repositories"
	"goravel/app/services"
)

func Web() {
	homeController := controllers.NewHomeController()
	healthController := controllers.NewHealthController(services.NewHealthService(facades.DB()))
	memberRecaptchaService := services.NewRecaptchaService(
		services.RecaptchaPolicy{
			Licensed:  facades.Config().GetBool("member_auth.recaptcha.licensed"),
			SiteKey:   facades.Config().GetString("member_auth.recaptcha.site_key"),
			SecretKey: facades.Config().GetString("member_auth.recaptcha.secret_key"),
			Actions: map[string]services.RecaptchaActionPolicy{
				"register": {
					Enabled: facades.Config().GetBool("member_auth.recaptcha.register_enabled"),
					Threshold: memberAuthThreshold(
						facades.Config().GetString("member_auth.recaptcha.register_threshold"),
					),
				},
				"login": {
					Enabled: facades.Config().GetBool("member_auth.recaptcha.login_enabled"),
					Threshold: memberAuthThreshold(
						facades.Config().GetString("member_auth.recaptcha.login_threshold"),
					),
				},
			},
		},
		services.NewGoogleRecaptchaVerifier(
			&http.Client{
				Timeout: time.Duration(
					facades.Config().GetInt("member_auth.recaptcha.timeout_seconds"),
				) * time.Second,
			},
			facades.Config().GetString("member_auth.recaptcha.endpoint"),
			facades.Config().GetString("member_auth.recaptcha.secret_key"),
		),
		services.NewLogRecaptchaAlerts(facades.Log()),
	)
	memberAuthPageController := controllers.NewMemberAuthPageController(memberRecaptchaService)
	memberDatabase := facades.DB()
	memberConfig := facades.Config()
	memberAuditService := services.NewMemberSecurityEventService(
		repositories.NewMemberSecurityEventRepository(memberDatabase),
	)
	memberTokenService := services.NewMemberTokenService(
		repositories.NewMemberTokenRepository(memberDatabase),
		time.Now,
	)
	memberAuthenticationService := services.NewMemberAuthenticationService(
		repositories.NewMemberRepository(memberDatabase),
		memberTokenService,
		services.NewGoravelMemberMailSender(facades.Mail()),
		services.NewMemberRateLimiter(
			repositories.NewMemberRateLimitRepository(memberDatabase),
			time.Now,
		),
		facades.Hash(),
		services.MemberAuthenticationConfig{
			BaseURL:                facades.Config().GetString("app.url"),
			EmailVerificationTTL:   time.Duration(memberConfig.GetInt("member_auth.email_verification_ttl_hours")) * time.Hour,
			RegisterHourlyLimit:    uint64(memberConfig.GetInt("member_auth.register_hourly_limit")),
			VerificationCooldown:   time.Duration(memberConfig.GetInt("member_auth.verification_cooldown_seconds")) * time.Second,
			VerificationDailyLimit: uint64(memberConfig.GetInt("member_auth.verification_daily_limit")),
		},
		memberRecaptchaService,
	)
	memberSessionService := services.NewMemberSessionService(
		repositories.NewMemberSessionRepository(memberDatabase),
		services.MemberSessionConfig{
			IdleTimeout:     time.Duration(memberConfig.GetInt("member_auth.session_idle_minutes")) * time.Minute,
			RememberTimeout: time.Duration(memberConfig.GetInt("member_auth.remember_days")) * 24 * time.Hour,
		},
		time.Now,
	)
	memberAuthenticationController := controllers.NewMemberAuthenticationController(
		memberAuthenticationService,
		memberSessionService,
	)
	memberCredentialsService := services.NewMemberCredentialsService(
		memberDatabase,
		repositories.NewMemberRepository(memberDatabase),
		memberTokenService,
		repositories.NewMemberSessionRepository(memberDatabase),
		services.NewGoravelMemberMailSender(facades.Mail()),
		services.NewMemberRateLimiter(
			repositories.NewMemberRateLimitRepository(memberDatabase),
			time.Now,
		),
		facades.Hash(),
		services.MemberCredentialsConfig{
			BaseURL:           facades.Config().GetString("app.url"),
			PasswordResetTTL:  time.Duration(memberConfig.GetInt("member_auth.password_reset_ttl_minutes")) * time.Minute,
			LoginMaxFailures:  uint64(memberConfig.GetInt("member_auth.login_max_failures")),
			LoginLockDuration: time.Duration(memberConfig.GetInt("member_auth.login_lock_minutes")) * time.Minute,
		},
		time.Now,
		memberRecaptchaService,
	)
	memberCredentialsService.WithAudit(memberAuditService)
	memberCredentialsController := controllers.NewMemberCredentialsController(
		memberCredentialsService,
		memberSessionService,
	)
	memberStatusController := controllers.NewMemberStatusController(
		services.NewMemberStatusService(
			repositories.NewMemberIdentityRepository(memberDatabase),
		),
	)
	memberIdentityService := services.NewMemberIdentityService(
		repositories.NewMemberRepository(memberDatabase),
		memberTokenService,
		repositories.NewMemberSessionRepository(memberDatabase),
		services.NewGoravelMemberMailSender(facades.Mail()),
		facades.Hash(),
		memberConfig.GetString("app.url"),
		time.Duration(memberConfig.GetInt("member_auth.email_verification_ttl_hours"))*time.Hour,
		time.Now,
	).WithAudit(memberAuditService)
	memberProfileController := controllers.NewMemberProfileController(
		memberIdentityService,
		memberCredentialsService,
	)
	memberStatusService := services.NewMemberStatusService(
		repositories.NewMemberIdentityRepository(memberDatabase),
	)
	memberProfilePageController := controllers.NewMemberProfilePageController(
		memberStatusService,
	)
	memberDeletionService := services.NewMemberDeletionService(
		memberDatabase,
		repositories.NewMemberRepository(memberDatabase),
		repositories.NewMemberIdentityRepository(memberDatabase),
		repositories.NewMemberTokenRepository(memberDatabase),
		repositories.NewMemberSessionRepository(memberDatabase),
		facades.Hash(),
		nil,
		time.Now,
	).WithAudit(memberAuditService)
	memberDeletionController := controllers.NewMemberDeletionController(memberDeletionService)
	lineProvider := services.NewLineOAuthProvider(services.LineOAuthConfig{
		ChannelID:     memberConfig.GetString("member_auth.line_login.channel_id"),
		ChannelSecret: memberConfig.GetString("member_auth.line_login.channel_secret"),
		CallbackURL:   memberConfig.GetString("member_auth.line_login.callback_url"),
		AuthorizeURL:  memberConfig.GetString("member_auth.line_login.authorize_url"),
		TokenURL:      memberConfig.GetString("member_auth.line_login.token_url"),
		VerifyURL:     memberConfig.GetString("member_auth.line_login.verify_url"),
		Client: &http.Client{
			Timeout: time.Duration(
				memberConfig.GetInt("member_auth.line_login.timeout_seconds"),
			) * time.Second,
		},
	})
	lineLoginService := services.NewLineLoginService(
		memberDatabase,
		repositories.NewMemberRepository(memberDatabase),
		repositories.NewMemberIdentityRepository(memberDatabase),
		memberTokenService,
		services.NewGoravelMemberMailSender(facades.Mail()),
		facades.Config().GetString("app.url"),
	).WithAudit(memberAuditService)
	lineLoginController := controllers.NewLineLoginController(
		lineProvider,
		lineLoginService,
		memberConfig.GetString("member_auth.line_login.channel_id") != "" &&
			memberConfig.GetString("member_auth.line_login.channel_secret") != "",
		memberSessionService,
		lineLoginService,
	)
	adminDatabase := facades.DB()
	adminAuditService := services.NewAdminSecurityEventService(
		repositories.NewAdminSecurityEventRepository(adminDatabase),
		time.Now,
	)
	adminSessionService := services.NewAdminSessionService(
		repositories.NewAdminSessionRepository(adminDatabase),
		time.Duration(facades.Config().GetInt("admin_auth.session_idle_minutes"))*time.Minute,
		time.Now,
	)
	adminCredentialsService := services.NewAdminCredentialsService(
		adminDatabase,
		repositories.NewAdminRepository(adminDatabase),
		services.NewAdminRateLimiter(
			repositories.NewAdminRateLimitRepository(adminDatabase),
			time.Now,
		),
		facades.Hash(),
		services.AdminCredentialsConfig{
			LoginMaxFailures:  uint64(facades.Config().GetInt("admin_auth.login_max_failures")),
			LoginLockDuration: time.Duration(facades.Config().GetInt("admin_auth.login_lock_minutes")) * time.Minute,
		},
		adminAuditService,
		time.Now,
	)
	adminAuthPageController := controllers.NewAdminAuthPageController()
	adminCredentialsController := controllers.NewAdminCredentialsController(
		adminCredentialsService,
		adminSessionService,
		adminAuditService,
	)
	adminStatusController := controllers.NewAdminStatusController()
	adminSessionMiddleware := membermiddleware.NewAdminSessionMiddleware(
		adminSessionService,
		repositories.NewAdminRepository(adminDatabase),
	)
	guestAdminMiddleware := membermiddleware.NewGuestAdminMiddleware(adminSessionService)
	memberSessionMiddleware := membermiddleware.NewMemberSessionMiddleware(
		memberSessionService,
		repositories.NewMemberRepository(memberDatabase),
	)
	guestMemberMiddleware := membermiddleware.NewGuestMemberMiddleware(memberSessionService)

	facades.Route().Get("/", homeController.Index)
	facades.Route().Get("/health", healthController.Show)
	facades.Route().Middleware(guestMemberMiddleware).Get(
		"/register",
		memberAuthPageController.Register,
	)
	facades.Route().Middleware(guestMemberMiddleware).Post(
		"/register",
		memberAuthenticationController.Register,
	)
	facades.Route().Get(
		"/email/verify/status",
		memberAuthPageController.EmailVerificationStatus,
	)
	facades.Route().Get("/email/verify/{token}", memberAuthenticationController.VerifyEmail)
	facades.Route().Post(
		"/email/verification-notification",
		memberAuthenticationController.ResendEmailVerification,
	)
	facades.Route().Middleware(guestMemberMiddleware).Get(
		"/login",
		memberAuthPageController.Login,
	)
	facades.Route().Middleware(guestMemberMiddleware).Post(
		"/login",
		memberCredentialsController.Login,
	)
	facades.Route().Get("/password/reset", memberAuthPageController.PasswordReset)
	facades.Route().Post("/password/reset", memberCredentialsController.RequestPasswordReset)
	facades.Route().Get(
		"/password/reset/{token}",
		memberAuthPageController.PasswordResetConfirm,
	)
	facades.Route().Post("/password/reset/{token}", memberCredentialsController.ResetPassword)
	facades.Route().Middleware(memberSessionMiddleware).Get(
		"/member/status",
		memberStatusController.Show,
	)
	facades.Route().Middleware(memberSessionMiddleware).Post(
		"/logout",
		memberCredentialsController.Logout,
	)
	facades.Route().Middleware(memberSessionMiddleware).Patch(
		"/member/profile",
		memberProfileController.Update,
	)
	facades.Route().Middleware(memberSessionMiddleware).Patch(
		"/member/email",
		memberProfileController.RequestEmailChange,
	)
	facades.Route().Middleware(memberSessionMiddleware).Patch(
		"/member/password",
		memberProfileController.ChangePassword,
	)
	facades.Route().Middleware(memberSessionMiddleware).Get(
		"/member/profile",
		memberProfilePageController.Profile,
	)
	facades.Route().Middleware(memberSessionMiddleware).Get(
		"/member/delete",
		memberProfilePageController.Delete,
	)
	facades.Route().Middleware(memberSessionMiddleware).Get(
		"/member/reauth/line",
		lineLoginController.BeginForDeletion,
	)
	facades.Route().Middleware(memberSessionMiddleware).Post(
		"/member/delete",
		memberDeletionController.Delete,
	)
	facades.Route().Get("/line/login", lineLoginController.Begin)
	facades.Route().Get("/line/callback", lineLoginController.Callback)
	facades.Route().Get("/line/bind/{token}", lineLoginController.VerifyBinding)
	facades.Route().Middleware(guestAdminMiddleware).Get(
		"/admin/login",
		adminAuthPageController.Login,
	)
	facades.Route().Middleware(guestAdminMiddleware).Post(
		"/admin/login",
		adminCredentialsController.Login,
	)
	facades.Route().Middleware(adminSessionMiddleware).Post(
		"/admin/logout",
		adminCredentialsController.Logout,
	)
	facades.Route().Middleware(adminSessionMiddleware).Get(
		"/admin/status",
		adminStatusController.Show,
	)
}

func memberAuthThreshold(value string) float64 {
	threshold, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return -1
	}
	return threshold
}
