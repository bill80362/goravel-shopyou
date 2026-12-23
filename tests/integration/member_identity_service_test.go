package integration

import (
	"testing"
	"time"

	"github.com/goravel/framework/contracts/database/db"
	"github.com/stretchr/testify/require"

	"goravel/app/facades"
	"goravel/app/repositories"
	"goravel/app/services"
	"goravel/tests/testutil"
)

func TestMemberIdentityServiceUpdatesProfileAndPendingEmail(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 9, 9, 0, 0, 0, time.UTC)
	member := testutil.CreateVerifiedMemberFixture(t, database, "profile@example.test")
	service, mailer := newTestMemberIdentityService(database, &now)
	eventRepository := repositories.NewMemberSecurityEventRepository(database)
	service.WithAudit(services.NewMemberSecurityEventService(
		eventRepository,
		func() time.Time { return now },
	))

	updated, err := service.UpdateProfile(member.ID, services.UpdateMemberProfileInput{
		Name:  "更新會員",
		Phone: "0987654321",
	})
	require.NoError(t, err)
	require.Equal(t, "更新會員", updated.Name)
	require.Equal(t, "0987654321", *updated.Phone)

	require.NoError(t, service.RequestEmailChange(member.ID, "new-profile@example.test"))
	pending, err := repositories.NewMemberRepository(database).FindByID(member.ID)
	require.NoError(t, err)
	require.Equal(t, "new-profile@example.test", pending.Email)
	require.NotNil(t, pending.VerifiedEmail)
	require.Equal(t, "profile@example.test", *pending.VerifiedEmail)
	require.Len(t, mailer.Verifications, 1)
	events, err := eventRepository.ListByMemberID(member.ID)
	require.NoError(t, err)
	require.Len(t, events, 2)
	require.Equal(t, "profile_updated", events[0].Event)
	require.Equal(t, "email_change_requested", events[1].Event)
}

func TestMemberIdentityServiceReauthenticatesAndDisablesMember(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 9, 10, 0, 0, 0, time.UTC)
	member := testutil.CreateVerifiedMemberFixture(t, database, "disable@example.test")
	passwordHash, err := facades.Hash().Make("Password1")
	require.NoError(t, err)
	require.NoError(t, repositories.NewMemberRepository(database).UpdatePasswordHash(member.ID, passwordHash))
	createMemberSession(t, database, member.ID, "disable-session", now)
	service, _ := newTestMemberIdentityService(database, &now)

	require.Error(t, service.Reauthenticate(member.ID, "WrongPass1"))
	require.NoError(t, service.Reauthenticate(member.ID, "Password1"))
	require.NoError(t, service.Disable(member.ID))
	disabled, err := repositories.NewMemberRepository(database).FindByID(member.ID)
	require.NoError(t, err)
	require.NotNil(t, disabled.DisabledAt)

	var activeSessions int64
	require.NoError(t, database.Select(
		&activeSessions,
		"SELECT COUNT(*) FROM `member_sessions` WHERE `member_id` = ? AND `revoked_at` IS NULL",
		member.ID,
	))
	require.Zero(t, activeSessions)

	require.NoError(t, service.Enable(member.ID))
	enabled, err := repositories.NewMemberRepository(database).FindByID(member.ID)
	require.NoError(t, err)
	require.Nil(t, enabled.DisabledAt)
}

func newTestMemberIdentityService(
	database db.DB,
	now *time.Time,
) (*services.MemberIdentityService, *testutil.RecordingMemberMailSender) {
	mailer := &testutil.RecordingMemberMailSender{}
	return newTestMemberIdentityServiceWithMailer(database, now, mailer)
}

func newTestMemberIdentityServiceWithMailer(
	database db.DB,
	now *time.Time,
	mailer *testutil.RecordingMemberMailSender,
) (*services.MemberIdentityService, *testutil.RecordingMemberMailSender) {
	return services.NewMemberIdentityService(
		repositories.NewMemberRepository(database),
		services.NewMemberTokenService(
			repositories.NewMemberTokenRepository(database),
			func() time.Time { return *now },
		),
		repositories.NewMemberSessionRepository(database),
		mailer,
		facades.Hash(),
		"https://shop.example.test",
		24*time.Hour,
		func() time.Time { return *now },
	), mailer
}
