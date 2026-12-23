package integration

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/app/repositories"
	"goravel/app/services"
	"goravel/tests/testutil"
)

func TestMemberSecurityEventServiceRedactsSecrets(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	member := testutil.CreateVerifiedMemberFixture(t, database, "audit@example.test")
	service := services.NewMemberSecurityEventService(
		repositories.NewMemberSecurityEventRepository(database),
	)

	err := service.Record(
		member.ID,
		"password_changed",
		"success",
		services.MemberSecurityActor{Type: "member", ID: "self"},
		map[string]any{
			"password":       "PlainPassword1",
			"reset_token":    "raw-token",
			"line_secret":    "provider-secret",
			"provider":       "email",
			"session_policy": "other_sessions_revoked",
		},
	)
	require.NoError(t, err)

	events, err := repositories.NewMemberSecurityEventRepository(database).ListByMemberID(member.ID)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, "password_changed", events[0].Event)
	serialized := strings.ToLower(events[0].Metadata)
	require.NotContains(t, serialized, "plainpassword1")
	require.NotContains(t, serialized, "raw-token")
	require.NotContains(t, serialized, "provider-secret")
	require.Contains(t, serialized, "session_policy")
}
