package integration

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"goravel/app/repositories"
	"goravel/app/services"
	"goravel/tests/testutil"
)

func TestMemberRateLimiterAllowsOnlyTheFinalSlotsUnderConcurrency(t *testing.T) {
	database := testutil.OpenTestDatabase(t)
	migrateTestDatabase(t)
	now := time.Date(2026, time.January, 6, 9, 0, 0, 0, time.UTC)
	limiter := services.NewMemberRateLimiter(
		repositories.NewMemberRateLimitRepository(database),
		func() time.Time { return now },
	)

	const requests = 6
	var allowed atomic.Int64
	errorsByRequest := make(chan error, requests)
	start := make(chan struct{})
	var wait sync.WaitGroup
	wait.Add(requests)
	for index := 0; index < requests; index++ {
		go func() {
			defer wait.Done()
			<-start
			result, err := limiter.Allow("register:203.0.113.50", 5, time.Hour)
			errorsByRequest <- err
			if result {
				allowed.Add(1)
			}
		}()
	}
	close(start)
	wait.Wait()
	close(errorsByRequest)

	for err := range errorsByRequest {
		require.NoError(t, err)
	}
	require.EqualValues(t, 5, allowed.Load())
}
