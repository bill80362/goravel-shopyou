package integration

import (
	"strings"
	"testing"
	"time"

	"github.com/goravel/framework/contracts/database/db"
	"github.com/stretchr/testify/require"

	"goravel/app/facades"
	"goravel/app/repositories"
	"goravel/app/services"
	"goravel/tests/testutil"
)

func TestMemberCredentialsLoginLocksFailuresAndClearsOnSuccess(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 4, 9, 0, 0, 0, time.UTC)
	member := testutil.CreateVerifiedMemberFixture(t, database, "login@example.test")
	passwordHash, err := facades.Hash().Make("Password1")
	require.NoError(t, err)
	require.NoError(t, repositories.NewMemberRepository(database).UpdatePasswordHash(member.ID, passwordHash))
	service := newTestMemberCredentialsService(database, &now, &testutil.RecordingMemberMailSender{})

	_, err = service.Login("unknown@example.test", "WrongPass1", "203.0.113.40")
	require.ErrorIs(t, err, services.ErrInvalidMemberCredentials)
	_, err = service.Login("login@example.test", "WrongPass1", "203.0.113.40")
	require.ErrorIs(t, err, services.ErrInvalidMemberCredentials)
	for attempt := 2; attempt <= 10; attempt++ {
		_, err = service.Login("login@example.test", "WrongPass1", "203.0.113.40")
		require.ErrorIs(t, err, services.ErrInvalidMemberCredentials)
	}
	_, err = service.Login("login@example.test", "Password1", "203.0.113.40")
	require.ErrorIs(t, err, services.ErrMemberRateLimited)

	now = now.Add(16 * time.Minute)
	authenticated, err := service.Login("login@example.test", "Password1", "203.0.113.40")
	require.NoError(t, err)
	require.Equal(t, member.ID, authenticated.ID)

	_, err = database.Update("UPDATE `members` SET `disabled_at` = NOW() WHERE `id` = ?", member.ID)
	require.NoError(t, err)
	_, err = service.Login("login@example.test", "Password1", "203.0.113.41")
	require.ErrorIs(t, err, services.ErrInvalidMemberCredentials)
}

func TestPasswordResetRevokesAllMemberSessions(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 4, 10, 0, 0, 0, time.UTC)
	mailer := &testutil.RecordingMemberMailSender{}
	member := testutil.CreateVerifiedMemberFixture(t, database, "reset@example.test")
	oldHash, err := facades.Hash().Make("OldPassword1")
	require.NoError(t, err)
	require.NoError(t, repositories.NewMemberRepository(database).UpdatePasswordHash(member.ID, oldHash))
	createMemberSession(t, database, member.ID, "reset-session-1", now)
	service := newTestMemberCredentialsService(database, &now, mailer)

	require.NoError(t, service.RequestPasswordReset("unknown@example.test"))
	require.Empty(t, mailer.PasswordResets)
	require.NoError(t, service.RequestPasswordReset("reset@example.test"))
	require.Len(t, mailer.PasswordResets, 1)
	parts := strings.Split(mailer.PasswordResets[0].URL, "/")
	rawToken := parts[len(parts)-1]

	require.NoError(t, service.ResetPassword(rawToken, "NewPassword1"))
	require.Error(t, service.ResetPassword(rawToken, "Another1"))
	updated, err := repositories.NewMemberRepository(database).FindByID(member.ID)
	require.NoError(t, err)
	require.True(t, facades.Hash().Check("NewPassword1", *updated.PasswordHash))

	var revoked int64
	require.NoError(t, database.Select(
		&revoked,
		"SELECT COUNT(*) FROM `member_sessions` WHERE `member_id` = ? AND `revoked_at` IS NOT NULL",
		member.ID,
	))
	require.EqualValues(t, 1, revoked)
}

func TestMemberCanChangePasswordAndRevokeOtherSessions(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 4, 11, 0, 0, 0, time.UTC)
	member := testutil.CreateVerifiedMemberFixture(t, database, "change@example.test")
	oldHash, err := facades.Hash().Make("OldPassword1")
	require.NoError(t, err)
	require.NoError(t, repositories.NewMemberRepository(database).UpdatePasswordHash(member.ID, oldHash))
	createMemberSession(t, database, member.ID, "change-session-current", now)
	createMemberSession(t, database, member.ID, "change-session-other", now)
	service := newTestMemberCredentialsService(database, &now, &testutil.RecordingMemberMailSender{})

	require.Error(t, service.ChangePassword(member.ID, "WrongOld1", "NewPassword1", "change-session-current"))
	require.NoError(t, service.ChangePassword(member.ID, "OldPassword1", "NewPassword1", "change-session-current"))

	var active int64
	require.NoError(t, database.Select(
		&active,
		"SELECT COUNT(*) FROM `member_sessions` WHERE `member_id` = ? AND `revoked_at` IS NULL",
		member.ID,
	))
	require.EqualValues(t, 1, active)
	updated, err := repositories.NewMemberRepository(database).FindByID(member.ID)
	require.NoError(t, err)
	require.True(t, facades.Hash().Check("NewPassword1", *updated.PasswordHash))
}

func TestPasswordResetDoesNotPartiallyCommitWhenSessionRevocationFails(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 10, 10, 0, 0, 0, time.UTC)
	mailer := &testutil.RecordingMemberMailSender{}
	member := testutil.CreateVerifiedMemberFixture(t, database, "atomic-reset@example.test")
	oldHash, err := facades.Hash().Make("OldPassword1")
	require.NoError(t, err)
	require.NoError(t, repositories.NewMemberRepository(database).UpdatePasswordHash(member.ID, oldHash))
	service := newTestMemberCredentialsService(database, &now, mailer)
	require.NoError(t, service.RequestPasswordReset(member.Email))
	parts := strings.Split(mailer.PasswordResets[0].URL, "/")
	rawToken := parts[len(parts)-1]

	require.NoError(t, database.Statement(
		"RENAME TABLE `member_sessions` TO `member_sessions_failure`",
	))
	t.Cleanup(func() {
		_ = database.Statement(
			"RENAME TABLE `member_sessions_failure` TO `member_sessions`",
		)
	})
	require.Error(t, service.ResetPassword(rawToken, "NewPassword1"))

	unchanged, err := repositories.NewMemberRepository(database).FindByID(member.ID)
	require.NoError(t, err)
	require.True(t, facades.Hash().Check("OldPassword1", *unchanged.PasswordHash))
	var consumed int64
	require.NoError(t, database.Select(
		&consumed,
		"SELECT COUNT(*) FROM `member_tokens` WHERE `token_hash` = ? AND `consumed_at` IS NOT NULL",
		services.HashMemberToken(rawToken),
	))
	require.Zero(t, consumed)
}

func TestMemberLoginRejectsWhenRequiredRecaptchaScoreIsLow(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 7, 10, 0, 0, 0, time.UTC)
	member := testutil.CreateVerifiedMemberFixture(t, database, "login-captcha@example.test")
	passwordHash, err := facades.Hash().Make("Password1")
	require.NoError(t, err)
	require.NoError(t, repositories.NewMemberRepository(database).UpdatePasswordHash(member.ID, passwordHash))
	verifier := &memberRecaptchaVerifier{
		result: services.RecaptchaProviderResult{Success: true, Score: 0.1, Action: "login"},
	}
	recaptcha := services.NewRecaptchaService(
		services.RecaptchaPolicy{
			Licensed:  true,
			SiteKey:   "site-key",
			SecretKey: "secret-key",
			Actions: map[string]services.RecaptchaActionPolicy{
				"login": {Enabled: true, Threshold: 0.5},
			},
		},
		verifier,
		nil,
	)
	service := newTestMemberCredentialsServiceWithRecaptcha(
		database,
		&now,
		&testutil.RecordingMemberMailSender{},
		recaptcha,
	)

	_, err = service.LoginWithToken(
		"login-captcha@example.test",
		"Password1",
		"browser-token",
		"203.0.113.71",
	)
	require.ErrorIs(t, err, services.ErrRecaptchaRejected)
	require.Equal(t, 1, verifier.calls)
}

func newTestMemberCredentialsService(
	database db.DB,
	now *time.Time,
	mailer *testutil.RecordingMemberMailSender,
) *services.MemberCredentialsService {
	return services.NewMemberCredentialsService(
		database,
		repositories.NewMemberRepository(database),
		services.NewMemberTokenService(
			repositories.NewMemberTokenRepository(database),
			func() time.Time { return *now },
		),
		repositories.NewMemberSessionRepository(database),
		mailer,
		services.NewMemberRateLimiter(
			repositories.NewMemberRateLimitRepository(database),
			func() time.Time { return *now },
		),
		facades.Hash(),
		services.MemberCredentialsConfig{
			BaseURL:           "https://shop.example.test",
			PasswordResetTTL:  time.Hour,
			LoginMaxFailures:  10,
			LoginLockDuration: 15 * time.Minute,
		},
		func() time.Time { return *now },
	)
}

func newTestMemberCredentialsServiceWithRecaptcha(
	database db.DB,
	now *time.Time,
	mailer *testutil.RecordingMemberMailSender,
	recaptcha *services.RecaptchaService,
) *services.MemberCredentialsService {
	return services.NewMemberCredentialsService(
		database,
		repositories.NewMemberRepository(database),
		services.NewMemberTokenService(
			repositories.NewMemberTokenRepository(database),
			func() time.Time { return *now },
		),
		repositories.NewMemberSessionRepository(database),
		mailer,
		services.NewMemberRateLimiter(
			repositories.NewMemberRateLimitRepository(database),
			func() time.Time { return *now },
		),
		facades.Hash(),
		services.MemberCredentialsConfig{
			BaseURL:           "https://shop.example.test",
			PasswordResetTTL:  time.Hour,
			LoginMaxFailures:  10,
			LoginLockDuration: 15 * time.Minute,
		},
		func() time.Time { return *now },
		recaptcha,
	)
}

func createMemberSession(
	t *testing.T,
	database db.DB,
	memberID uint64,
	sessionID string,
	now time.Time,
) {
	t.Helper()
	_, err := database.Table("member_sessions").InsertGetID(map[string]any{
		"session_id":    sessionID,
		"member_id":     memberID,
		"remember":      false,
		"last_activity": now,
		"expires_at":    now.Add(2 * time.Hour),
		"created_at":    now,
	})
	require.NoError(t, err)
}
