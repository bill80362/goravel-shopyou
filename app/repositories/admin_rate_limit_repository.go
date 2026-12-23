package repositories

import (
	"time"

	"github.com/goravel/framework/contracts/database/db"

	"goravel/app/models"
)

type AdminRateLimitRepository struct {
	database db.DB
}

func NewAdminRateLimitRepository(database db.DB) *AdminRateLimitRepository {
	return &AdminRateLimitRepository{database: database}
}

func (r *AdminRateLimitRepository) IncrementWindow(
	hash string,
	now time.Time,
	window time.Duration,
) (uint64, error) {
	returnValue := uint64(0)
	err := r.database.Transaction(func(transaction db.Tx) error {
		err := transaction.Statement(
			"INSERT INTO `admin_rate_limits` "+
				"(`key_hash`, `attempts`, `window_started_at`, `window_ends_at`, `updated_at`) "+
				"VALUES (?, 1, ?, ?, ?) "+
				"ON DUPLICATE KEY UPDATE "+
				"`attempts` = IF(`window_ends_at` <= ?, 1, `attempts` + 1), "+
				"`window_started_at` = IF(`window_ends_at` <= ?, ?, `window_started_at`), "+
				"`window_ends_at` = IF(`window_ends_at` <= ?, ?, `window_ends_at`), "+
				"`updated_at` = ?",
			hash,
			now,
			now.Add(window),
			now,
			now,
			now,
			now,
			now,
			now.Add(window),
			now,
		)
		if err != nil {
			return err
		}
		rateLimit := &models.AdminRateLimit{}
		if err := transaction.Select(
			rateLimit,
			"SELECT * FROM `admin_rate_limits` WHERE `key_hash` = ? FOR UPDATE",
			hash,
		); err != nil {
			return err
		}
		returnValue = rateLimit.Attempts
		return nil
	})

	return returnValue, err
}

func (r *AdminRateLimitRepository) Lock(hash string, lockedUntil time.Time) error {
	_, err := r.database.Update(
		"UPDATE `admin_rate_limits` SET `locked_until` = ?, `updated_at` = ? WHERE `key_hash` = ?",
		lockedUntil,
		lockedUntil,
		hash,
	)
	return err
}

func (r *AdminRateLimitRepository) LockedUntil(hash string) (*time.Time, error) {
	rateLimit := &models.AdminRateLimit{}
	if err := r.database.Select(
		rateLimit,
		"SELECT * FROM `admin_rate_limits` WHERE `key_hash` = ?",
		hash,
	); err != nil {
		return nil, err
	}
	return rateLimit.LockedUntil, nil
}

func (r *AdminRateLimitRepository) Clear(hash string) error {
	_, err := r.database.Delete("DELETE FROM `admin_rate_limits` WHERE `key_hash` = ?", hash)
	return err
}
