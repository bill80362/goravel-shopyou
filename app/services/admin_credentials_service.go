package services

import (
	"database/sql"
	"errors"
	"time"

	"github.com/goravel/framework/contracts/database/db"
	contracthash "github.com/goravel/framework/contracts/hash"

	"goravel/app/models"
	"goravel/app/repositories"
)

var (
	ErrInvalidAdminCredentials = errors.New("登入資料無效")
)

type AdminCredentialsConfig struct {
	LoginMaxFailures  uint64
	LoginLockDuration time.Duration
}

type AdminCredentialsService struct {
	database        db.DB
	adminRepository *repositories.AdminRepository
	rateLimiter     *AdminRateLimiter
	hasher          contracthash.Hash
	config          AdminCredentialsConfig
	now             func() time.Time
	audit           *AdminSecurityEventService
}

func NewAdminCredentialsService(
	database db.DB,
	adminRepository *repositories.AdminRepository,
	rateLimiter *AdminRateLimiter,
	hasher contracthash.Hash,
	config AdminCredentialsConfig,
	audit *AdminSecurityEventService,
	now func() time.Time,
) *AdminCredentialsService {
	return &AdminCredentialsService{
		database:        database,
		adminRepository: adminRepository,
		rateLimiter:     rateLimiter,
		hasher:          hasher,
		config:          config,
		now:             now,
		audit:           audit,
	}
}

func (s *AdminCredentialsService) Login(
	account string,
	password string,
	clientIP string,
) (*models.Admin, error) {
	normalizedAccount := models.NormalizeAdminAccount(account)
	rateLimitKey := "admin-login:" + normalizedAccount + ":" + clientIP
	locked, err := s.rateLimiter.IsLocked(rateLimitKey)
	if err != nil {
		return nil, err
	}
	if locked {
		if s.audit != nil {
			_ = s.audit.RecordAnonymous(
				"admin_login_locked",
				"denied",
				AdminSecurityActor{Type: "anonymous"},
				map[string]any{"key_hash": hashAdminRateLimitKey(rateLimitKey)},
			)
		}
		return nil, ErrAdminRateLimited
	}

	admin, err := s.adminRepository.FindByAccount(normalizedAccount)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if err == nil && s.hasher.Check(password, admin.PasswordHash) {
		if err := s.rateLimiter.Clear(rateLimitKey); err != nil {
			return nil, err
		}
		if s.audit != nil {
			if err := s.audit.Record(
				admin.ID,
				"admin_login",
				"success",
				AdminSecurityActor{Type: "admin", ID: "admin"},
				nil,
			); err != nil {
				return nil, err
			}
		}
		return admin, nil
	}

	if err := s.rateLimiter.RecordFailure(
		rateLimitKey,
		s.config.LoginMaxFailures,
		s.config.LoginLockDuration,
	); err != nil {
		return nil, err
	}
	if s.audit != nil {
		event := "admin_login_failed"
		result := "denied"
		isLocked, lockErr := s.rateLimiter.IsLocked(rateLimitKey)
		if lockErr == nil && isLocked {
			event = "admin_login_locked"
			result = "locked"
		}
		_ = s.audit.RecordAnonymous(
			event,
			result,
			AdminSecurityActor{Type: "anonymous"},
			map[string]any{"key_hash": hashAdminRateLimitKey(rateLimitKey)},
		)
	}
	return nil, ErrInvalidAdminCredentials
}
