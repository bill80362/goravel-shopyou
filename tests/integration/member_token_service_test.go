package integration

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"goravel/app/models"
	"goravel/app/repositories"
	"goravel/app/services"
	"goravel/tests/testutil"
)

func TestMemberTokenServiceStoresOnlyHashAndConsumesOnce(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	member := testutil.CreateVerifiedMemberFixture(t, database, "token@example.test")
	service := services.NewMemberTokenService(
		repositories.NewMemberTokenRepository(database),
		func() time.Time { return time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC) },
	)

	raw, err := service.Issue(member.ID, "email_verification", time.Hour, "")
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(raw), 43)
	otherRaw, err := service.Issue(member.ID, "password_reset", time.Hour, "")
	require.NoError(t, err)
	require.NotEqual(t, raw, otherRaw)

	stored := &models.MemberToken{}
	require.NoError(t, database.Select(
		stored,
		"SELECT * FROM `member_tokens` WHERE `purpose` = 'email_verification'",
	))
	expectedHash := sha256.Sum256([]byte(raw))
	require.Equal(t, hex.EncodeToString(expectedHash[:]), stored.TokenHash)
	require.False(t, strings.Contains(stored.TokenHash, raw))

	consumed, err := service.Consume(raw, "email_verification")
	require.NoError(t, err)
	require.Equal(t, member.ID, consumed.MemberID)
	_, err = service.Consume(raw, "email_verification")
	require.Error(t, err)
}

func TestMemberTokenServiceRejectsExpiredAndWrongPurposeTokens(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	member := testutil.CreateVerifiedMemberFixture(t, database, "expired-token@example.test")
	service := services.NewMemberTokenService(
		repositories.NewMemberTokenRepository(database),
		func() time.Time { return time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC) },
	)

	expired, err := service.Issue(member.ID, "password_reset", -time.Minute, "")
	require.NoError(t, err)
	_, err = service.Consume(expired, "password_reset")
	require.Error(t, err)

	valid, err := service.Issue(member.ID, "email_verification", time.Hour, "")
	require.NoError(t, err)
	_, err = service.Consume(valid, "password_reset")
	require.Error(t, err)
}
