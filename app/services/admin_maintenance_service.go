package services

import (
	"errors"
	"time"

	"github.com/goravel/framework/contracts/database/db"
	contracthash "github.com/goravel/framework/contracts/hash"

	"goravel/app/models"
	"goravel/app/repositories"
)

var ErrAdminAlreadyExists = errors.New("管理員帳號已存在")

type AdminMaintenanceService struct {
	database db.DB
	hasher   contracthash.Hash
	audit    *AdminSecurityEventService
	now      func() time.Time
}

func NewAdminMaintenanceService(
	database db.DB,
	hasher contracthash.Hash,
	audit *AdminSecurityEventService,
	now func() time.Time,
) *AdminMaintenanceService {
	return &AdminMaintenanceService{
		database: database,
		hasher:   hasher,
		audit:    audit,
		now:      now,
	}
}

func (s *AdminMaintenanceService) CreateAdmin(
	account string,
	password string,
	actorID string,
) (*models.Admin, error) {
	normalizedAccount := models.NormalizeAdminAccount(account)
	if normalizedAccount == "" {
		return nil, ErrInvalidAdminCredentials
	}
	if err := ValidateAdminPassword(password); err != nil {
		return nil, err
	}
	passwordHash, err := s.hasher.Make(password)
	if err != nil {
		return nil, err
	}

	admin := &models.Admin{}
	err = s.database.Transaction(func(transaction db.Tx) error {
		adminRepository := repositories.NewAdminRepository(transaction)
		count, err := adminRepository.Count()
		if err != nil {
			return err
		}
		if count != 0 {
			return ErrAdminAlreadyExists
		}
		admin = &models.Admin{
			Account:      normalizedAccount,
			PasswordHash: passwordHash,
			SingletonKey: "only-admin",
		}
		if err := adminRepository.Create(admin); err != nil {
			return err
		}
		if s.audit != nil {
			if err := s.audit.WithTransaction(transaction).Record(
				admin.ID,
				"admin_created",
				"success",
				AdminSecurityActor{Type: "host", ID: actorID},
				nil,
			); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return admin, nil
}

func (s *AdminMaintenanceService) ResetPassword(
	account string,
	password string,
	actorID string,
) error {
	normalizedAccount := models.NormalizeAdminAccount(account)
	if err := ValidateAdminPassword(password); err != nil {
		return err
	}
	passwordHash, err := s.hasher.Make(password)
	if err != nil {
		return err
	}

	return s.database.Transaction(func(transaction db.Tx) error {
		adminRepository := repositories.NewAdminRepository(transaction)
		admin, err := adminRepository.FindByAccount(normalizedAccount)
		if err != nil {
			return err
		}
		if err := adminRepository.UpdatePasswordHash(admin.ID, passwordHash); err != nil {
			return err
		}
		sessionRepository := repositories.NewAdminSessionRepository(transaction)
		if err := sessionRepository.RevokeAll(admin.ID, s.currentTime()); err != nil {
			return err
		}
		if s.audit != nil {
			if err := s.audit.WithTransaction(transaction).Record(
				admin.ID,
				"admin_password_reset",
				"success",
				AdminSecurityActor{Type: "host", ID: actorID},
				nil,
			); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *AdminMaintenanceService) Unlock(account string, actorID string) error {
	normalizedAccount := models.NormalizeAdminAccount(account)
	return s.database.Transaction(func(transaction db.Tx) error {
		admin, err := repositories.NewAdminRepository(transaction).FindByAccount(normalizedAccount)
		if err != nil {
			return err
		}
		if _, err := transaction.Delete("DELETE FROM `admin_rate_limits`"); err != nil {
			return err
		}
		if s.audit != nil {
			if err := s.audit.WithTransaction(transaction).Record(
				admin.ID,
				"admin_unlock",
				"success",
				AdminSecurityActor{Type: "host", ID: actorID},
				nil,
			); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *AdminMaintenanceService) currentTime() time.Time {
	if s.now != nil {
		return s.now().UTC()
	}
	return time.Now().UTC()
}
