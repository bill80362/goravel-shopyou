package session

import (
	"database/sql"
	"errors"
	"time"

	"github.com/goravel/framework/contracts/database/db"
)

type Driver struct {
	database db.DB
}

func New(database db.DB) *Driver {
	return &Driver{database: database}
}

func (d *Driver) Close() error {
	return nil
}

func (d *Driver) Destroy(id string) error {
	_, err := d.database.Delete("DELETE FROM `sessions` WHERE `id` = ?", id)
	return err
}

func (d *Driver) Gc(maxLifetime int) error {
	_, err := d.database.Delete(
		"DELETE FROM `sessions` WHERE `last_activity` < ?",
		time.Now().Add(-time.Duration(maxLifetime)*time.Second).Unix(),
	)
	return err
}

func (d *Driver) Open(string, string) error {
	return nil
}

func (d *Driver) Read(id string) (string, error) {
	var row struct {
		Payload string `db:"payload"`
	}
	if err := d.database.Select(&row, "SELECT `payload` FROM `sessions` WHERE `id` = ?", id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}

	return row.Payload, nil
}

func (d *Driver) Write(id string, data string) error {
	return d.database.Statement(
		"INSERT INTO `sessions` (`id`, `payload`, `last_activity`) VALUES (?, ?, ?) "+
			"ON DUPLICATE KEY UPDATE `payload` = VALUES(`payload`), `last_activity` = VALUES(`last_activity`)",
		id,
		data,
		time.Now().Unix(),
	)
}
