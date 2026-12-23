package testutil

import (
	"testing"
	"time"

	"github.com/goravel/framework/contracts/database/db"
	"github.com/stretchr/testify/require"

	"goravel/app/models"
	"goravel/app/repositories"
)

func CreateVerifiedMemberFixture(t testing.TB, database db.DB, email string) *models.Member {
	t.Helper()

	environment, err := ReadDatabaseEnvironment()
	require.NoError(t, err)
	require.Equal(t, "shopyou_test", environment.Test.Database)

	normalizedEmail := models.NormalizeEmail(email)
	phone := "0900000000"
	passwordHash := "fixture-password-hash"
	verifiedAt := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	member := &models.Member{
		Email:           normalizedEmail,
		VerifiedEmail:   &normalizedEmail,
		PasswordHash:    &passwordHash,
		Name:            "測試會員",
		Phone:           &phone,
		EmailVerifiedAt: &verifiedAt,
		CreatedAt:       verifiedAt,
		UpdatedAt:       verifiedAt,
	}
	require.NoError(t, repositories.NewMemberRepository(database).Create(member))

	return member
}
