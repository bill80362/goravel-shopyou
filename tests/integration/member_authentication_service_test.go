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

func TestRegisterAndVerifyMemberEmail(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 3, 9, 0, 0, 0, time.UTC)
	mailer := &testutil.RecordingMemberMailSender{}
	memberRepository := repositories.NewMemberRepository(database)
	service := newTestMemberAuthenticationService(database, now, mailer)

	member, err := service.Register(services.RegisterMemberInput{
		Email:    "  Member@Example.Test ",
		Password: "Password1",
		Name:     "測試會員",
		Phone:    "0912345678",
	}, "203.0.113.10")
	require.NoError(t, err)
	require.NotZero(t, member.ID)
	require.Equal(t, "member@example.test", member.Email)
	require.Nil(t, member.VerifiedEmail)
	require.NotNil(t, member.PasswordHash)
	require.NotEqual(t, "Password1", *member.PasswordHash)
	require.Len(t, mailer.Verifications, 1)

	parts := strings.Split(mailer.Verifications[0].URL, "/")
	rawToken := parts[len(parts)-1]
	require.NoError(t, service.VerifyEmail(rawToken))
	verified, err := memberRepository.FindByVerifiedEmail("member@example.test")
	require.NoError(t, err)
	require.Equal(t, member.ID, verified.ID)
	require.NotNil(t, verified.EmailVerifiedAt)
}

func TestRegisterRejectsInvalidPasswordAndHourlyAbuse(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 3, 10, 0, 0, 0, time.UTC)
	service := newTestMemberAuthenticationService(database, now, &testutil.RecordingMemberMailSender{})

	_, err := service.Register(services.RegisterMemberInput{
		Email:    "invalid@example.test",
		Password: "password",
		Name:     "Invalid",
		Phone:    "0912345678",
	}, "203.0.113.20")
	require.Error(t, err)

	for index := 0; index < 4; index++ {
		_, err = service.Register(services.RegisterMemberInput{
			Email:    "member-" + string(rune('a'+index)) + "@example.test",
			Password: "Password1",
			Name:     "Limited",
			Phone:    "0912345678",
		}, "203.0.113.20")
		require.NoError(t, err)
	}
	_, err = service.Register(services.RegisterMemberInput{
		Email:    "over-limit@example.test",
		Password: "Password1",
		Name:     "Limited",
		Phone:    "0912345678",
	}, "203.0.113.20")
	require.ErrorIs(t, err, services.ErrMemberRateLimited)
}

func TestRequestEmailVerificationUsesCooldownAndHidesUnknownEmail(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 3, 11, 0, 0, 0, time.UTC)
	mailer := &testutil.RecordingMemberMailSender{}
	service := newTestMemberAuthenticationService(database, now, mailer)
	_, err := service.Register(services.RegisterMemberInput{
		Email:    "pending@example.test",
		Password: "Password1",
		Name:     "Pending",
		Phone:    "0912345678",
	}, "203.0.113.30")
	require.NoError(t, err)
	mailer.Verifications = nil

	require.NoError(t, service.RequestEmailVerification("unknown@example.test"))
	require.Empty(t, mailer.Verifications)
	require.NoError(t, service.RequestEmailVerification("pending@example.test"))
	require.Len(t, mailer.Verifications, 1)
	require.ErrorIs(
		t,
		service.RequestEmailVerification("pending@example.test"),
		services.ErrMemberRateLimited,
	)
	require.Len(t, mailer.Verifications, 1)
}

func TestRegisterRejectsWhenRequiredRecaptchaScoreIsLow(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 7, 9, 0, 0, 0, time.UTC)
	verifier := &memberRecaptchaVerifier{
		result: services.RecaptchaProviderResult{Success: true, Score: 0.2, Action: "register"},
	}
	recaptcha := services.NewRecaptchaService(
		services.RecaptchaPolicy{
			Licensed:  true,
			SiteKey:   "site-key",
			SecretKey: "secret-key",
			Actions: map[string]services.RecaptchaActionPolicy{
				"register": {Enabled: true, Threshold: 0.5},
			},
		},
		verifier,
		nil,
	)
	service := newTestMemberAuthenticationServiceWithRecaptcha(
		database,
		now,
		&testutil.RecordingMemberMailSender{},
		recaptcha,
	)

	_, err := service.Register(services.RegisterMemberInput{
		Email:          "recaptcha@example.test",
		Password:       "Password1",
		Name:           "Captcha",
		Phone:          "0912345678",
		RecaptchaToken: "browser-token",
	}, "203.0.113.70")
	require.ErrorIs(t, err, services.ErrRecaptchaRejected)
	require.Equal(t, 1, verifier.calls)
}

func TestEmailVerificationTokenCannotVerifyLaterEmailChange(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 10, 9, 0, 0, 0, time.UTC)
	registrationMail := &testutil.RecordingMemberMailSender{}
	authenticationService := newTestMemberAuthenticationService(database, now, registrationMail)
	member, err := authenticationService.Register(services.RegisterMemberInput{
		Email:    "original@example.test",
		Password: "Password1",
		Name:     "Member",
		Phone:    "0912345678",
	}, "203.0.113.80")
	require.NoError(t, err)
	oldParts := strings.Split(registrationMail.Verifications[0].URL, "/")

	changeMail := &testutil.RecordingMemberMailSender{}
	identityService, _ := newTestMemberIdentityServiceWithMailer(database, &now, changeMail)
	require.NoError(t, identityService.RequestEmailChange(member.ID, "changed@example.test"))
	require.Error(t, authenticationService.VerifyEmail(oldParts[len(oldParts)-1]))
	unchanged, err := repositories.NewMemberRepository(database).FindByID(member.ID)
	require.NoError(t, err)
	require.Nil(t, unchanged.VerifiedEmail)

	newParts := strings.Split(changeMail.Verifications[0].URL, "/")
	require.NoError(t, authenticationService.VerifyEmail(newParts[len(newParts)-1]))
	verified, err := repositories.NewMemberRepository(database).FindByVerifiedEmail(
		"changed@example.test",
	)
	require.NoError(t, err)
	require.Equal(t, member.ID, verified.ID)
}

func newTestMemberAuthenticationService(
	database db.DB,
	now time.Time,
	mailer *testutil.RecordingMemberMailSender,
) *services.MemberAuthenticationService {
	return services.NewMemberAuthenticationService(
		repositories.NewMemberRepository(database),
		services.NewMemberTokenService(repositories.NewMemberTokenRepository(database), func() time.Time { return now }),
		mailer,
		services.NewMemberRateLimiter(repositories.NewMemberRateLimitRepository(database), func() time.Time { return now }),
		facades.Hash(),
		services.MemberAuthenticationConfig{
			BaseURL:                "https://shop.example.test",
			EmailVerificationTTL:   time.Hour,
			RegisterHourlyLimit:    5,
			VerificationCooldown:   time.Minute,
			VerificationDailyLimit: 5,
		},
	)
}

func newTestMemberAuthenticationServiceWithRecaptcha(
	database db.DB,
	now time.Time,
	mailer *testutil.RecordingMemberMailSender,
	recaptcha *services.RecaptchaService,
) *services.MemberAuthenticationService {
	return services.NewMemberAuthenticationService(
		repositories.NewMemberRepository(database),
		services.NewMemberTokenService(repositories.NewMemberTokenRepository(database), func() time.Time { return now }),
		mailer,
		services.NewMemberRateLimiter(repositories.NewMemberRateLimitRepository(database), func() time.Time { return now }),
		facades.Hash(),
		services.MemberAuthenticationConfig{
			BaseURL:                "https://shop.example.test",
			EmailVerificationTTL:   time.Hour,
			RegisterHourlyLimit:    5,
			VerificationCooldown:   time.Minute,
			VerificationDailyLimit: 5,
		},
		recaptcha,
	)
}

type memberRecaptchaVerifier struct {
	result services.RecaptchaProviderResult
	calls  int
}

func (v *memberRecaptchaVerifier) Verify(
	_ string,
	_ string,
) (services.RecaptchaProviderResult, error) {
	v.calls++
	return v.result, nil
}
