package cache

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	contractscache "github.com/goravel/framework/contracts/cache"
	"github.com/goravel/framework/contracts/database/db"
	"github.com/goravel/framework/contracts/log"
	"github.com/goravel/framework/contracts/testing/docker"
)

const (
	tableName      = "cache"
	lockKeyPrefix  = "lock:"
	defaultLockTTL = 60 * time.Second
)

type Driver struct {
	database db.DB
	log      log.Log
	context  context.Context
}

type storedValue struct {
	Value      string `db:"value"`
	Expiration int64  `db:"expiration"`
}

func New(database db.DB, logger log.Log) *Driver {
	return &Driver{
		database: database,
		log:      logger,
		context:  context.Background(),
	}
}

func (d *Driver) Add(key string, value any, ttl time.Duration) bool {
	encoded, expiration, err := encode(value, ttl)
	if err != nil {
		d.logError(key, err)
		return false
	}

	_, _ = d.database.WithContext(d.context).Delete(
		"DELETE FROM `cache` WHERE `key` = ? AND `expiration` > 0 AND `expiration` <= ?",
		key,
		time.Now().Unix(),
	)
	result, err := d.database.WithContext(d.context).Insert(
		"INSERT IGNORE INTO `cache` (`key`, `value`, `expiration`) VALUES (?, ?, ?)",
		key,
		encoded,
		expiration,
	)
	if err != nil {
		d.logError(key, err)
		return false
	}

	return result.RowsAffected == 1
}

func (d *Driver) Decrement(key string, values ...int64) (int64, error) {
	value := int64(1)
	if len(values) > 0 {
		value = values[0]
	}

	return d.Increment(key, -value)
}

func (d *Driver) Docker() (docker.CacheDriver, error) {
	return nil, fmt.Errorf("database cache does not provide a Docker test driver")
}

func (d *Driver) Forever(key string, value any) bool {
	return d.Put(key, value, 0) == nil
}

func (d *Driver) Forget(key string) bool {
	result, err := d.database.WithContext(d.context).Delete("DELETE FROM `cache` WHERE `key` = ?", key)
	if err != nil {
		d.logError(key, err)
		return false
	}

	return result.RowsAffected > 0
}

func (d *Driver) Flush() bool {
	_, err := d.database.WithContext(d.context).Delete("DELETE FROM `cache`")
	if err != nil {
		d.log.Errorf("failed to flush database cache: %v", err)
		return false
	}

	return true
}

func (d *Driver) Get(key string, defaults ...any) any {
	var row storedValue
	err := d.database.WithContext(d.context).Select(
		&row,
		"SELECT `value`, `expiration` FROM `cache` WHERE `key` = ?",
		key,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return firstDefault(defaults)
	}
	if err != nil {
		d.logError(key, err)
		return firstDefault(defaults)
	}
	if row.Expiration > 0 && row.Expiration <= time.Now().Unix() {
		d.Forget(key)
		return firstDefault(defaults)
	}

	var value any
	if err := json.Unmarshal([]byte(row.Value), &value); err != nil {
		d.logError(key, err)
		return firstDefault(defaults)
	}

	return value
}

func (d *Driver) GetBool(key string, defaults ...bool) bool {
	value := d.Get(key)
	switch value := value.(type) {
	case bool:
		return value
	case nil:
		if len(defaults) > 0 {
			return defaults[0]
		}
	}

	return false
}

func (d *Driver) GetInt(key string, defaults ...int) int {
	return int(d.GetInt64(key))
}

func (d *Driver) GetInt64(key string, defaults ...int64) int64 {
	value := d.Get(key)
	switch value := value.(type) {
	case float64:
		return int64(value)
	case int64:
		return value
	case json.Number:
		number, _ := value.Int64()
		return number
	case string:
		number, _ := strconv.ParseInt(value, 10, 64)
		return number
	case nil:
		if len(defaults) > 0 {
			return defaults[0]
		}
	}

	return 0
}

func (d *Driver) GetString(key string, defaults ...string) string {
	value := d.Get(key)
	if stringValue, ok := value.(string); ok {
		return stringValue
	}
	if value == nil && len(defaults) > 0 {
		return defaults[0]
	}

	return ""
}

func (d *Driver) Has(key string) bool {
	return d.Get(key) != nil
}

func (d *Driver) Increment(key string, values ...int64) (int64, error) {
	increment := int64(1)
	if len(values) > 0 {
		increment = values[0]
	}

	_, err := d.database.WithContext(d.context).Insert(
		"INSERT INTO `cache` (`key`, `value`, `expiration`) VALUES (?, ?, 0) "+
			"ON DUPLICATE KEY UPDATE `value` = CAST((CAST(`value` AS SIGNED) + ?) AS CHAR)",
		key,
		increment,
		increment,
	)
	if err != nil {
		return 0, err
	}

	return d.GetInt64(key), nil
}

func (d *Driver) Lock(key string, durations ...time.Duration) contractscache.Lock {
	ttl := defaultLockTTL
	if len(durations) > 0 {
		ttl = durations[0]
	}

	return NewLock(d, key, ttl)
}

func (d *Driver) Put(key string, value any, ttl time.Duration) error {
	encoded, expiration, err := encode(value, ttl)
	if err != nil {
		return err
	}

	return d.database.WithContext(d.context).Statement(
		"INSERT INTO `cache` (`key`, `value`, `expiration`) VALUES (?, ?, ?) "+
			"ON DUPLICATE KEY UPDATE `value` = VALUES(`value`), `expiration` = VALUES(`expiration`)",
		key,
		encoded,
		expiration,
	)
}

func (d *Driver) Pull(key string, defaults ...any) any {
	value := d.Get(key, defaults...)
	d.Forget(key)
	return value
}

func (d *Driver) Remember(key string, ttl time.Duration, callback func() (any, error)) (any, error) {
	if d.Has(key) {
		return d.Get(key), nil
	}

	value, err := callback()
	if err != nil {
		return nil, err
	}

	return value, d.Put(key, value, ttl)
}

func (d *Driver) RememberForever(key string, callback func() (any, error)) (any, error) {
	return d.Remember(key, 0, callback)
}

func (d *Driver) WithContext(ctx context.Context) contractscache.Driver {
	clone := *d
	clone.context = ctx
	return &clone
}

func (d *Driver) logError(key string, err error) {
	d.log.Errorf("database cache operation failed for key %q: %v", key, err)
}

func encode(value any, ttl time.Duration) (string, int64, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", 0, err
	}

	expiration := int64(0)
	if ttl > 0 {
		expiration = time.Now().Add(ttl).Unix()
	}

	return string(encoded), expiration, nil
}

func firstDefault(defaults []any) any {
	if len(defaults) == 0 {
		return nil
	}

	return defaults[0]
}
