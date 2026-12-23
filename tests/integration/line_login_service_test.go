package integration

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/goravel/framework/contracts/database/db"
	"github.com/stretchr/testify/require"

	"goravel/app/models"
	"goravel/app/repositories"
	"goravel/app/services"
	"goravel/tests/testutil"
)

func TestLineLoginUsesExistingMemberIdentity(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	member := testutil.CreateVerifiedMemberFixture(t, database, "existing-line@example.test")
	require.NoError(t, repositories.NewMemberIdentityRepository(database).Create(&models.MemberIdentity{
		MemberID:        member.ID,
		Provider:        "line",
		ProviderSubject: "line-existing",
	}))
	service, _ := newTestLineLoginService(t, database)

	result, err := service.Complete(&services.LineProfile{
		Subject: "line-existing",
		Name:    "Different Provider Name",
		Email:   "different@example.test",
	})
	require.NoError(t, err)
	require.True(t, result.SessionEligible)
	require.Equal(t, member.ID, result.Member.ID)
}

func TestLineLoginCreatesMemberWithoutEmail(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	service, mailer := newTestLineLoginService(t, database)

	result, err := service.Complete(&services.LineProfile{
		Subject: "line-no-email",
		Name:    "LINE 會員",
	})
	require.NoError(t, err)
	require.True(t, result.SessionEligible)
	require.Empty(t, result.Member.Email)
	require.Nil(t, result.Member.PasswordHash)
	require.Empty(t, mailer.Verifications)

	identity, err := repositories.NewMemberIdentityRepository(database).Find("line", "line-no-email")
	require.NoError(t, err)
	require.Equal(t, result.Member.ID, identity.MemberID)
}

func TestLineLoginDoesNotMergeVerifiedEmailBeforeVerification(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	member := testutil.CreateVerifiedMemberFixture(t, database, "owned@example.test")
	service, mailer := newTestLineLoginService(t, database)

	result, err := service.Complete(&services.LineProfile{
		Subject: "line-pending-link",
		Name:    "LINE 會員",
		Email:   "owned@example.test",
	})
	require.NoError(t, err)
	require.False(t, result.SessionEligible)
	require.Equal(t, member.ID, result.Member.ID)
	_, err = repositories.NewMemberIdentityRepository(database).Find("line", "line-pending-link")
	require.Error(t, err)
	require.Len(t, mailer.Verifications, 1)

	parts := strings.Split(mailer.Verifications[0].URL, "/")
	require.NoError(t, service.VerifyLineBinding(parts[len(parts)-1]))
	identity, err := repositories.NewMemberIdentityRepository(database).Find("line", "line-pending-link")
	require.NoError(t, err)
	require.Equal(t, member.ID, identity.MemberID)
}

func TestLineLoginConcurrentBindingCreatesOneMemberIdentity(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	service, _ := newTestLineLoginService(t, database)

	results := make(chan error, 2)
	start := make(chan struct{})
	var wait sync.WaitGroup
	wait.Add(2)
	for index := 0; index < 2; index++ {
		go func() {
			defer wait.Done()
			<-start
			_, err := service.Complete(&services.LineProfile{
				Subject: "line-concurrent",
				Name:    "Concurrent LINE",
			})
			results <- err
		}()
	}
	close(start)
	wait.Wait()
	close(results)

	successes := 0
	failures := 0
	for err := range results {
		if err == nil {
			successes++
		} else {
			failures++
		}
	}
	require.Equal(t, 1, successes)
	require.Equal(t, 1, failures)

	var memberCount int64
	require.NoError(t, database.Select(
		&memberCount,
		"SELECT COUNT(*) FROM `members`",
	))
	require.EqualValues(t, 1, memberCount)
	var identityCount int64
	require.NoError(t, database.Select(
		&identityCount,
		"SELECT COUNT(*) FROM `member_identities` WHERE `provider` = 'line' "+
			"AND `provider_subject` = 'line-concurrent'",
	))
	require.EqualValues(t, 1, identityCount)
}

func newTestLineLoginService(
	t *testing.T,
	database db.DB,
) (*services.LineLoginService, *testutil.RecordingMemberMailSender) {
	t.Helper()
	mailer := &testutil.RecordingMemberMailSender{}
	return services.NewLineLoginService(
		database,
		repositories.NewMemberRepository(database),
		repositories.NewMemberIdentityRepository(database),
		services.NewMemberTokenService(
			repositories.NewMemberTokenRepository(database),
			time.Now,
		),
		mailer,
		"https://shop.example.test",
	), mailer
}
