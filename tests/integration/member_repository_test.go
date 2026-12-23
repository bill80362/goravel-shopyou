package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"goravel/app/models"
	"goravel/app/repositories"
	"goravel/tests/testutil"
)

func TestMemberRepositoriesRoundTripAndEnforceUniqueness(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Now().UTC().Truncate(time.Second)
	phone := "0912345678"

	memberRepository := repositories.NewMemberRepository(database)
	member := &models.Member{
		Email: "member@example.test",
		Name:  "Member",
		Phone: &phone,
	}
	require.NoError(t, memberRepository.Create(member))
	require.NotZero(t, member.ID)

	foundMember, err := memberRepository.FindByID(member.ID)
	require.NoError(t, err)
	require.Equal(t, "member@example.test", foundMember.Email)
	require.Equal(t, "Member", foundMember.Name)

	verifiedEmail := "member@example.test"
	require.NoError(t, memberRepository.MarkEmailVerified(member.ID, verifiedEmail, now))
	foundMember, err = memberRepository.FindByVerifiedEmail(verifiedEmail)
	require.NoError(t, err)
	require.Equal(t, member.ID, foundMember.ID)

	other := &models.Member{
		Email:         "other@example.test",
		VerifiedEmail: &verifiedEmail,
		Name:          "Other",
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	require.Error(t, memberRepository.Create(other))

	identityRepository := repositories.NewMemberIdentityRepository(database)
	identity := &models.MemberIdentity{
		MemberID:        member.ID,
		Provider:        "line",
		ProviderSubject: "line-member-1",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	require.NoError(t, identityRepository.Create(identity))
	require.NotZero(t, identity.ID)
	foundIdentity, err := identityRepository.Find("line", "line-member-1")
	require.NoError(t, err)
	require.Equal(t, member.ID, foundIdentity.MemberID)
	require.Error(t, identityRepository.Create(&models.MemberIdentity{
		MemberID:        member.ID,
		Provider:        "line",
		ProviderSubject: "line-member-1",
		CreatedAt:       now,
		UpdatedAt:       now,
	}))

	tokenRepository := repositories.NewMemberTokenRepository(database)
	token := &models.MemberToken{
		MemberID:  member.ID,
		Purpose:   "email_verification",
		TokenHash: "hash-1",
		ExpiresAt: now.Add(time.Hour),
		CreatedAt: now,
	}
	require.NoError(t, tokenRepository.Create(token))
	foundToken, err := tokenRepository.FindByHash("hash-1")
	require.NoError(t, err)
	require.Equal(t, member.ID, foundToken.MemberID)

	sessionRepository := repositories.NewMemberSessionRepository(database)
	session := &models.MemberSession{
		SessionID:    "session-1",
		MemberID:     member.ID,
		Remember:     true,
		LastActivity: now,
		ExpiresAt:    now.Add(30 * 24 * time.Hour),
		CreatedAt:    now,
	}
	require.NoError(t, sessionRepository.Create(session))
	foundSession, err := sessionRepository.FindBySessionID("session-1")
	require.NoError(t, err)
	require.True(t, foundSession.Remember)

	rateLimitRepository := repositories.NewMemberRateLimitRepository(database)
	rateLimit := &models.MemberRateLimit{
		KeyHash:         "rate-limit-1",
		Attempts:        1,
		WindowStartedAt: now,
		WindowEndsAt:    now.Add(time.Hour),
		UpdatedAt:       now,
	}
	require.NoError(t, rateLimitRepository.Create(rateLimit))
	foundRateLimit, err := rateLimitRepository.FindByHash("rate-limit-1")
	require.NoError(t, err)
	require.EqualValues(t, 1, foundRateLimit.Attempts)
}
