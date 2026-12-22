package cache

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

type Lock struct {
	driver   *Driver
	key      string
	owner    string
	duration *time.Duration
	acquired bool
}

func NewLock(driver *Driver, key string, durations ...time.Duration) *Lock {
	token := make([]byte, 16)
	_, _ = rand.Read(token)

	lock := &Lock{
		driver: driver,
		key:    lockKeyPrefix + key,
		owner:  hex.EncodeToString(token),
	}
	if len(durations) > 0 {
		duration := durations[0]
		lock.duration = &duration
	}

	return lock
}

func (l *Lock) Block(timeout time.Duration, callbacks ...func()) bool {
	return l.BlockWithTicker(timeout, 25*time.Millisecond, callbacks...)
}

func (l *Lock) BlockWithTicker(timeout time.Duration, ticker time.Duration, callbacks ...func()) bool {
	deadline := time.Now().Add(timeout)
	for !l.Get(callbacks...) {
		if !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(ticker)
	}

	return true
}

func (l *Lock) Get(callbacks ...func()) bool {
	duration := time.Duration(0)
	if l.duration != nil {
		duration = *l.duration
	}
	if !l.driver.Add(l.key, l.owner, duration) {
		return false
	}

	l.acquired = true
	if len(callbacks) == 0 {
		return true
	}

	callbacks[0]()
	return l.Release()
}

func (l *Lock) Release() bool {
	if !l.acquired {
		return false
	}

	result, err := l.driver.database.WithContext(l.driver.context).Delete(
		"DELETE FROM `cache` WHERE `key` = ? AND `value` = ?",
		l.key,
		`"`+l.owner+`"`,
	)
	if err != nil {
		l.driver.logError(l.key, err)
		return false
	}

	l.acquired = false
	return result.RowsAffected > 0
}

func (l *Lock) ForceRelease() bool {
	if !l.driver.Forget(l.key) {
		return false
	}

	l.acquired = false
	return true
}
