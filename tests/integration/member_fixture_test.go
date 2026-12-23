package integration

import (
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/tests/testutil"
)

func TestMemberFixturesUseOnlyTestDatabaseAndCleanUpBetweenTests(t *testing.T) {
	t.Run("first fixture", func(t *testing.T) {
		database := testutil.OpenTestDatabase(t)
		migrateTestDatabase(t)

		member := testutil.CreateVerifiedMemberFixture(t, database, "fixture-one@example.test")
		require.NotZero(t, member.ID)
	})

	t.Run("second fixture", func(t *testing.T) {
		database := testutil.OpenTestDatabase(t)
		migrateTestDatabase(t)

		var count int64
		require.NoError(t, database.Select(&count, "SELECT COUNT(*) FROM `members`"))
		require.Zero(t, count)

		member := testutil.CreateVerifiedMemberFixture(t, database, "fixture-two@example.test")
		require.NotZero(t, member.ID)
	})
}
