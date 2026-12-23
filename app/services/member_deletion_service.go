package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/goravel/framework/contracts/database/db"
	contracthash "github.com/goravel/framework/contracts/hash"

	"goravel/app/repositories"
)

var ErrMemberDeletionBlocked = errors.New("會員帳號尚不能刪除")

type MemberDeletionBlocker interface {
	Check(memberID uint64) (string, error)
}

type MemberDeletionCredential struct {
	Password              string
	LineReauthenticatedAt time.Time
}

type MemberDeletionService struct {
	database     db.DB
	memberRepo   *repositories.MemberRepository
	identityRepo *repositories.MemberIdentityRepository
	tokenRepo    *repositories.MemberTokenRepository
	sessionRepo  *repositories.MemberSessionRepository
	hasher       contracthash.Hash
	blockers     []MemberDeletionBlocker
	now          func() time.Time
	audit        *MemberSecurityEventService
}

func NewMemberDeletionService(
	database db.DB,
	memberRepo *repositories.MemberRepository,
	identityRepo *repositories.MemberIdentityRepository,
	tokenRepo *repositories.MemberTokenRepository,
	sessionRepo *repositories.MemberSessionRepository,
	hasher contracthash.Hash,
	blockers []MemberDeletionBlocker,
	now func() time.Time,
) *MemberDeletionService {
	return &MemberDeletionService{
		database:     database,
		memberRepo:   memberRepo,
		identityRepo: identityRepo,
		tokenRepo:    tokenRepo,
		sessionRepo:  sessionRepo,
		hasher:       hasher,
		blockers:     blockers,
		now:          now,
	}
}

func (s *MemberDeletionService) Delete(
	memberID uint64,
	credential MemberDeletionCredential,
) error {
	member, err := s.memberRepo.FindByID(memberID)
	if err != nil {
		return err
	}
	if member.PasswordHash != nil {
		if !s.hasher.Check(credential.Password, *member.PasswordHash) {
			return ErrInvalidMemberCredentials
		}
	} else {
		age := s.currentTime().Sub(credential.LineReauthenticatedAt)
		if credential.LineReauthenticatedAt.IsZero() || age < 0 || age > 5*time.Minute {
			return ErrInvalidMemberCredentials
		}
	}

	for _, blocker := range s.blockers {
		reason, err := blocker.Check(memberID)
		if err != nil {
			return err
		}
		if reason != "" {
			return ErrMemberDeletionBlocked
		}
	}

	anonymizedEmail, err := randomAnonymousEmail(memberID)
	if err != nil {
		return err
	}
	now := s.currentTime()
	if err := s.database.Transaction(func(transaction db.Tx) error {
		memberRepository := repositories.NewMemberRepository(transaction)
		identityRepository := repositories.NewMemberIdentityRepository(transaction)
		tokenRepository := repositories.NewMemberTokenRepository(transaction)
		sessionRepository := repositories.NewMemberSessionRepository(transaction)

		if err := memberRepository.Anonymize(memberID, anonymizedEmail, "已匿名會員", now); err != nil {
			return err
		}
		if err := identityRepository.DeleteByMemberID(memberID); err != nil {
			return err
		}
		if err := tokenRepository.DeleteByMemberID(memberID); err != nil {
			return err
		}
		if err := sessionRepository.DeleteByMemberID(memberID); err != nil {
			return err
		}
		if s.audit != nil {
			return s.audit.WithTransaction(transaction).Record(
				memberID,
				"member_deleted",
				"success",
				MemberSecurityActor{Type: "member"},
				nil,
			)
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

func randomAnonymousEmail(memberID uint64) (string, error) {
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	return fmt.Sprintf(
		"deleted-%d-%s@invalid.example",
		memberID,
		hex.EncodeToString(random),
	), nil
}

func (s *MemberDeletionService) currentTime() time.Time {
	if s.now != nil {
		return s.now().UTC()
	}
	return time.Now().UTC()
}

func (s *MemberDeletionService) WithAudit(
	audit *MemberSecurityEventService,
) *MemberDeletionService {
	s.audit = audit
	return s
}
