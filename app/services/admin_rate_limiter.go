package services

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"goravel/app/repositories"
)

var ErrAdminRateLimited = errors.New("請稍後再試")

type AdminRateLimiter struct {
	repository *repositories.AdminRateLimitRepository
	now        func() time.Time
}

func NewAdminRateLimiter(
	repository *repositories.AdminRateLimitRepository,
	now func() time.Time,
) *AdminRateLimiter {
	return &AdminRateLimiter{repository: repository, now: now}
}

func (l *AdminRateLimiter) IsLocked(key string) (bool, error) {
	lockedUntil, err := l.repository.LockedUntil(hashAdminRateLimitKey(key))
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return lockedUntil != nil && lockedUntil.After(l.currentTime()), nil
}

func (l *AdminRateLimiter) RecordFailure(key string, maxFailures uint64, lockDuration time.Duration) error {
	now := l.currentTime()
	hash := hashAdminRateLimitKey(key)
	attempts, err := l.repository.IncrementWindow(hash, now, lockDuration)
	if err != nil {
		return err
	}
	if attempts >= maxFailures {
		return l.repository.Lock(hash, now.Add(lockDuration))
	}
	return nil
}

func (l *AdminRateLimiter) Clear(key string) error {
	return l.repository.Clear(hashAdminRateLimitKey(key))
}

func (l *AdminRateLimiter) currentTime() time.Time {
	if l.now != nil {
		return l.now().UTC()
	}
	return time.Now().UTC()
}

func hashAdminRateLimitKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}
