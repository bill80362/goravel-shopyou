package services

import (
	"errors"
	"time"

	"goravel/app/models"
	"goravel/app/repositories"
)

var (
	ErrAdminSessionExpired = errors.New("管理員 Session 已過期")
	ErrAdminSessionRevoked = errors.New("管理員 Session 已撤銷")
)

type AdminSessionService struct {
	repository  *repositories.AdminSessionRepository
	idleTimeout time.Duration
	now         func() time.Time
}

func NewAdminSessionService(
	repository *repositories.AdminSessionRepository,
	idleTimeout time.Duration,
	now func() time.Time,
) *AdminSessionService {
	return &AdminSessionService{
		repository:  repository,
		idleTimeout: idleTimeout,
		now:         now,
	}
}

func (s *AdminSessionService) Start(adminID uint64, sessionID string) (*models.AdminSession, error) {
	now := s.currentTime()
	session := &models.AdminSession{
		SessionID:    sessionID,
		AdminID:      adminID,
		LastActivity: now,
		ExpiresAt:    now.Add(s.idleTimeout),
		CreatedAt:    now,
	}
	if err := s.repository.Create(session); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *AdminSessionService) Resolve(sessionID string) (*models.AdminSession, error) {
	session, err := s.repository.FindBySessionID(sessionID)
	if err != nil {
		return nil, err
	}
	if session.RevokedAt != nil {
		return nil, ErrAdminSessionRevoked
	}
	if !session.ExpiresAt.After(s.currentTime()) {
		return nil, ErrAdminSessionExpired
	}
	return session, nil
}

func (s *AdminSessionService) Touch(sessionID string) (*models.AdminSession, error) {
	session, err := s.Resolve(sessionID)
	if err != nil {
		return nil, err
	}
	now := s.currentTime()
	expiresAt := now.Add(s.idleTimeout)
	updated, err := s.repository.Touch(sessionID, now, expiresAt)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, ErrAdminSessionRevoked
	}
	session.LastActivity = now
	session.ExpiresAt = expiresAt
	return session, nil
}

func (s *AdminSessionService) Logout(sessionID string) error {
	return s.repository.Revoke(sessionID, s.currentTime())
}

func (s *AdminSessionService) RevokeAll(adminID uint64) error {
	return s.repository.RevokeAll(adminID, s.currentTime())
}

func (s *AdminSessionService) currentTime() time.Time {
	if s.now != nil {
		return s.now().UTC()
	}
	return time.Now().UTC()
}
