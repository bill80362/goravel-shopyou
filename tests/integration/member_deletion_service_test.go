package integration

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/goravel/framework/contracts/database/db"
	"github.com/stretchr/testify/require"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/repositories"
	"goravel/app/services"
	"goravel/tests/testutil"
)

func TestMemberDeletionRejectsBlockersAndInvalidReauthentication(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	member := testutil.CreateVerifiedMemberFixture(t, database, "blocked-delete@example.test")
	passwordHash, err := facades.Hash().Make("Password1")
	require.NoError(t, err)
	require.NoError(t, repositories.NewMemberRepository(database).UpdatePasswordHash(member.ID, passwordHash))
	service := newTestMemberDeletionService(
		database,
		&testMemberDeletionBlocker{reason: "存在進行中訂單"},
	)

	err = service.Delete(member.ID, services.MemberDeletionCredential{
		Password: "Password1",
	})
	require.ErrorIs(t, err, services.ErrMemberDeletionBlocked)

	service = newTestMemberDeletionService(database)
	err = service.Delete(member.ID, services.MemberDeletionCredential{
		Password: "WrongPassword1",
	})
	require.ErrorIs(t, err, services.ErrInvalidMemberCredentials)
	unchanged, err := repositories.NewMemberRepository(database).FindByID(member.ID)
	require.NoError(t, err)
	require.Nil(t, unchanged.AnonymizedAt)
}

func TestMemberDeletionAnonymizesAndReleasesEmail(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	member := testutil.CreateVerifiedMemberFixture(t, database, "delete-me@example.test")
	passwordHash, err := facades.Hash().Make("Password1")
	require.NoError(t, err)
	memberRepository := repositories.NewMemberRepository(database)
	require.NoError(t, memberRepository.UpdatePasswordHash(member.ID, passwordHash))
	identity := &models.MemberIdentity{
		MemberID:        member.ID,
		Provider:        "line",
		ProviderSubject: "delete-line-subject",
	}
	require.NoError(t, repositories.NewMemberIdentityRepository(database).Create(identity))
	_, err = database.Insert(
		"INSERT INTO `member_tokens` (`member_id`, `purpose`, `token_hash`, `expires_at`, `created_at`) "+
			"VALUES (?, 'email_verification', 'delete-token-hash', DATE_ADD(NOW(), INTERVAL 1 HOUR), NOW())",
		member.ID,
	)
	require.NoError(t, err)
	createMemberSession(t, database, member.ID, "delete-session", time.Now().UTC())
	service := newTestMemberDeletionService(database)

	require.NoError(t, service.Delete(member.ID, services.MemberDeletionCredential{
		Password: "Password1",
	}))
	anonymized, err := memberRepository.FindByID(member.ID)
	require.NoError(t, err)
	require.NotNil(t, anonymized.DisabledAt)
	require.NotNil(t, anonymized.AnonymizedAt)
	require.NotEqual(t, "delete-me@example.test", anonymized.Email)
	require.Nil(t, anonymized.VerifiedEmail)
	require.Nil(t, anonymized.PasswordHash)
	require.Nil(t, anonymized.Phone)

	_, err = memberRepository.FindByVerifiedEmail("delete-me@example.test")
	require.True(t, errors.Is(err, sql.ErrNoRows))
	for _, table := range []string{"member_identities", "member_tokens", "member_sessions"} {
		var count int64
		require.NoError(t, database.Select(
			&count,
			"SELECT COUNT(*) FROM `"+table+"` WHERE `member_id` = ?",
			member.ID,
		))
		require.Zero(t, count, table)
	}
}

func TestLineOnlyMemberDeletionRequiresProviderReauthentication(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	member := &models.Member{Name: "LINE 會員", Email: ""}
	require.NoError(t, repositories.NewMemberRepository(database).Create(member))
	service := newTestMemberDeletionService(database)

	require.ErrorIs(t, service.Delete(
		member.ID,
		services.MemberDeletionCredential{},
	), services.ErrInvalidMemberCredentials)
	require.ErrorIs(t, service.Delete(
		member.ID,
		services.MemberDeletionCredential{LineReauthenticatedAt: time.Now().Add(-6 * time.Minute)},
	), services.ErrInvalidMemberCredentials)
	require.NoError(t, service.Delete(
		member.ID,
		services.MemberDeletionCredential{LineReauthenticatedAt: time.Now()},
	))
}

func newTestMemberDeletionService(
	database db.DB,
	blockers ...services.MemberDeletionBlocker,
) *services.MemberDeletionService {
	return services.NewMemberDeletionService(
		database,
		repositories.NewMemberRepository(database),
		repositories.NewMemberIdentityRepository(database),
		repositories.NewMemberTokenRepository(database),
		repositories.NewMemberSessionRepository(database),
		facades.Hash(),
		blockers,
		time.Now,
	)
}

type testMemberDeletionBlocker struct {
	reason string
}

func (b *testMemberDeletionBlocker) Check(uint64) (string, error) {
	return b.reason, nil
}
