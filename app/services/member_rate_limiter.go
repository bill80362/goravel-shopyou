package services

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"goravel/app/repositories"
)

var ErrMemberRateLimited = errors.New("請稍後再試")

type MemberRateLimiter struct {
	repository *repositories.MemberRateLimitRepository
	now        func() time.Time
}

func NewMemberRateLimiter(
	repository *repositories.MemberRateLimitRepository,
	now func() time.Time,
) *MemberRateLimiter {
	return &MemberRateLimiter{
		repository: repository,
		now:        now,
	}
}

func (l *MemberRateLimiter) Allow(key string, limit uint64, window time.Duration) (bool, error) {
	now := l.currentTime()
	attempts, err := l.repository.IncrementWindow(hashRateLimitKey(key), now, window)
	if err != nil {
		return false, err
	}

	return attempts <= limit, nil
}

func (l *MemberRateLimiter) IsLocked(key string) (bool, error) {
	lockedUntil, err := l.repository.LockedUntil(hashRateLimitKey(key))
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return lockedUntil != nil && lockedUntil.After(l.currentTime()), nil
}

func (l *MemberRateLimiter) RecordFailure(
	key string,
	maxFailures uint64,
	lockDuration time.Duration,
) error {
	now := l.currentTime()
	hash := hashRateLimitKey(key)
	attempts, err := l.repository.IncrementWindow(hash, now, lockDuration)
	if err != nil {
		return err
	}
	if attempts >= maxFailures {
		return l.repository.Lock(hash, now.Add(lockDuration))
	}

	return nil
}

func (l *MemberRateLimiter) Clear(key string) error {
	return l.repository.Clear(hashRateLimitKey(key))
}

func (l *MemberRateLimiter) currentTime() time.Time {
	if l.now != nil {
		return l.now().UTC()
	}

	return time.Now().UTC()
}

func hashRateLimitKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}
