package integration

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/app/models"
	"goravel/app/repositories"
	"goravel/tests/testutil"
)

func TestAdminRepositoryAndConcurrentUniqueCreation(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)

	adminRepository := repositories.NewAdminRepository(database)
	first := &models.Admin{
		Account:      models.NormalizeAdminAccount("  SHOP-ADMIN  "),
		PasswordHash: "hash-one",
	}
	require.NoError(t, adminRepository.Create(first))
	require.Equal(t, "shop-admin", first.Account)

	found, err := adminRepository.FindByAccount(" SHOP-ADMIN ")
	require.NoError(t, err)
	require.Equal(t, first.ID, found.ID)

	var wait sync.WaitGroup
	results := make(chan error, 2)
	for _, hash := range []string{"hash-two", "hash-three"} {
		hash := hash
		wait.Add(1)
		go func() {
			defer wait.Done()
			results <- repositories.NewAdminRepository(database).Create(&models.Admin{
				Account:      "shop-admin",
				PasswordHash: hash,
			})
		}()
	}
	wait.Wait()
	close(results)

	errorCount := 0
	for err := range results {
		if err != nil {
			errorCount++
		}
	}
	require.GreaterOrEqual(t, errorCount, 1)

	count, err := adminRepository.Count()
	require.NoError(t, err)
	require.Equal(t, int64(1), count)

	unchanged, err := adminRepository.FindByAccount("shop-admin")
	require.NoError(t, err)
	require.Equal(t, "hash-one", unchanged.PasswordHash)
}
