package services

import (
	"errors"
	"time"

	"goravel/app/models"
	"goravel/app/repositories"
)

var (
	ErrMemberSessionExpired = errors.New("會員 Session 已過期")
	ErrMemberSessionRevoked = errors.New("會員 Session 已撤銷")
)

type MemberSessionConfig struct {
	IdleTimeout     time.Duration
	RememberTimeout time.Duration
}

type MemberSessionService struct {
	repository *repositories.MemberSessionRepository
	config     MemberSessionConfig
	now        func() time.Time
}

func NewMemberSessionService(
	repository *repositories.MemberSessionRepository,
	config MemberSessionConfig,
	now func() time.Time,
) *MemberSessionService {
	return &MemberSessionService{
		repository: repository,
		config:     config,
		now:        now,
	}
}

func (s *MemberSessionService) Start(
	memberID uint64,
	sessionID string,
	remember bool,
) (*models.MemberSession, error) {
	now := s.currentTime()
	session := &models.MemberSession{
		SessionID:    sessionID,
		MemberID:     memberID,
		Remember:     remember,
		LastActivity: now,
		ExpiresAt:    now.Add(s.timeout(remember)),
		CreatedAt:    now,
	}
	if err := s.repository.Create(session); err != nil {
		return nil, err
	}

	return session, nil
}

func (s *MemberSessionService) Resolve(sessionID string) (*models.MemberSession, error) {
	session, err := s.repository.FindBySessionID(sessionID)
	if err != nil {
		return nil, err
	}
	if session.RevokedAt != nil {
		return nil, ErrMemberSessionRevoked
	}
	if !session.ExpiresAt.After(s.currentTime()) {
		return nil, ErrMemberSessionExpired
	}

	return session, nil
}

func (s *MemberSessionService) Touch(sessionID string) (*models.MemberSession, error) {
	session, err := s.Resolve(sessionID)
	if err != nil {
		return nil, err
	}
	now := s.currentTime()
	expiresAt := now.Add(s.timeout(session.Remember))
	updated, err := s.repository.Touch(sessionID, now, expiresAt)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, ErrMemberSessionRevoked
	}
	session.LastActivity = now
	session.ExpiresAt = expiresAt

	return session, nil
}

func (s *MemberSessionService) Logout(sessionID string) error {
	return s.repository.Revoke(sessionID, s.currentTime())
}

func (s *MemberSessionService) RevokeOtherSessions(memberID uint64, currentSessionID string) error {
	return s.repository.RevokeAll(memberID, currentSessionID, s.currentTime())
}

func (s *MemberSessionService) timeout(remember bool) time.Duration {
	if remember {
		return s.config.RememberTimeout
	}

	return s.config.IdleTimeout
}

func (s *MemberSessionService) currentTime() time.Time {
	if s.now != nil {
		return s.now().UTC()
	}

	return time.Now().UTC()
}
