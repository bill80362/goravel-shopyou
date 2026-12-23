package integration

import (
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/app/models"
	"goravel/app/repositories"
	"goravel/app/services"
	"goravel/tests/testutil"
)

func TestMemberStatusShowsLineProviderAndMissingPurchaseFields(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	member := &models.Member{Email: "", Name: "LINE 會員"}
	require.NoError(t, repositories.NewMemberRepository(database).Create(member))
	require.NoError(t, repositories.NewMemberIdentityRepository(database).Create(&models.MemberIdentity{
		MemberID:        member.ID,
		Provider:        "line",
		ProviderSubject: "line-status",
	}))

	status, err := services.NewMemberStatusService(
		repositories.NewMemberIdentityRepository(database),
	).Build(member)
	require.NoError(t, err)
	require.Equal(t, []string{"line"}, status.Providers)
	require.ElementsMatch(t, []string{"email", "phone"}, status.MissingPurchaseFields)
	require.False(t, status.PurchaseEligible)
}
