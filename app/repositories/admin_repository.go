package repositories

import (
	"time"

	"github.com/goravel/framework/contracts/database/db"

	"goravel/app/models"
)

type AdminRepository struct {
	database db.Tx
}

func NewAdminRepository(database db.Tx) *AdminRepository {
	return &AdminRepository{database: database}
}

func (r *AdminRepository) Create(admin *models.Admin) error {
	now := time.Now().UTC()
	if admin.CreatedAt.IsZero() {
		admin.CreatedAt = now
	}
	if admin.UpdatedAt.IsZero() {
		admin.UpdatedAt = now
	}
	admin.Account = models.NormalizeAdminAccount(admin.Account)

	id, err := r.database.Table("admins").InsertGetID(map[string]any{
		"account":       admin.Account,
		"password_hash": admin.PasswordHash,
		"singleton_key": "only-admin",
		"created_at":    admin.CreatedAt,
		"updated_at":    admin.UpdatedAt,
	})
	if err != nil {
		return err
	}
	admin.ID = uint64(id)

	return nil
}

func (r *AdminRepository) FindByID(id uint64) (*models.Admin, error) {
	admin := &models.Admin{}
	err := r.database.Select(admin, "SELECT * FROM `admins` WHERE `id` = ?", id)
	return admin, err
}

func (r *AdminRepository) FindByAccount(account string) (*models.Admin, error) {
	admin := &models.Admin{}
	err := r.database.Select(
		admin,
		"SELECT * FROM `admins` WHERE `account` = ? LIMIT 1",
		models.NormalizeAdminAccount(account),
	)
	return admin, err
}

func (r *AdminRepository) Count() (int64, error) {
	var count int64
	err := r.database.Select(&count, "SELECT COUNT(*) FROM `admins`")
	return count, err
}

func (r *AdminRepository) UpdatePasswordHash(id uint64, passwordHash string) error {
	now := time.Now().UTC()
	_, err := r.database.Update(
		"UPDATE `admins` SET `password_hash` = ?, `updated_at` = ? WHERE `id` = ?",
		passwordHash,
		now,
		id,
	)
	return err
}
