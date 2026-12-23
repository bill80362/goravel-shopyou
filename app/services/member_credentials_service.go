package services

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/goravel/framework/contracts/database/db"
	contracthash "github.com/goravel/framework/contracts/hash"

	"goravel/app/models"
	"goravel/app/repositories"
)

var ErrInvalidMemberCredentials = errors.New("登入資料無效")

type MemberCredentialsConfig struct {
	BaseURL           string
	PasswordResetTTL  time.Duration
	LoginMaxFailures  uint64
	LoginLockDuration time.Duration
}

type MemberCredentialsService struct {
	database          db.DB
	memberRepository  *repositories.MemberRepository
	tokenService      *MemberTokenService
	sessionRepository *repositories.MemberSessionRepository
	mailSender        MemberMailSender
	rateLimiter       *MemberRateLimiter
	hasher            contracthash.Hash
	config            MemberCredentialsConfig
	now               func() time.Time
	recaptcha         *RecaptchaService
	audit             *MemberSecurityEventService
}

func NewMemberCredentialsService(
	database db.DB,
	memberRepository *repositories.MemberRepository,
	tokenService *MemberTokenService,
	sessionRepository *repositories.MemberSessionRepository,
	mailSender MemberMailSender,
	rateLimiter *MemberRateLimiter,
	hasher contracthash.Hash,
	config MemberCredentialsConfig,
	now func() time.Time,
	recaptcha ...*RecaptchaService,
) *MemberCredentialsService {
	service := &MemberCredentialsService{
		database:          database,
		memberRepository:  memberRepository,
		tokenService:      tokenService,
		sessionRepository: sessionRepository,
		mailSender:        mailSender,
		rateLimiter:       rateLimiter,
		hasher:            hasher,
		config:            config,
		now:               now,
	}
	if len(recaptcha) > 0 {
		service.recaptcha = recaptcha[0]
	}
	return service
}

func (s *MemberCredentialsService) Login(
	email string,
	password string,
	clientIP string,
) (*models.Member, error) {
	return s.login(email, password, "", clientIP)
}

func (s *MemberCredentialsService) LoginWithToken(
	email string,
	password string,
	recaptchaToken string,
	clientIP string,
) (*models.Member, error) {
	return s.login(email, password, recaptchaToken, clientIP)
}

func (s *MemberCredentialsService) login(
	email string,
	password string,
	recaptchaToken string,
	clientIP string,
) (*models.Member, error) {
	if s.recaptcha != nil {
		evaluation, err := s.recaptcha.EvaluateForIP("login", recaptchaToken, clientIP)
		if err != nil {
			return nil, err
		}
		if !evaluation.Allowed {
			return nil, ErrRecaptchaRejected
		}
	}
	normalizedEmail := models.NormalizeEmail(email)
	rateLimitKey := "login:" + normalizedEmail + ":" + clientIP
	locked, err := s.rateLimiter.IsLocked(rateLimitKey)
	if err != nil {
		return nil, err
	}
	if locked {
		return nil, ErrMemberRateLimited
	}

	candidates, err := s.memberRepository.FindLoginCandidates(normalizedEmail)
	if err != nil {
		return nil, err
	}
	for i := range candidates {
		member := &candidates[i]
		if member.DisabledAt != nil || member.PasswordHash == nil {
			continue
		}
		if s.hasher.Check(password, *member.PasswordHash) {
			if err := s.rateLimiter.Clear(rateLimitKey); err != nil {
				return nil, err
			}
			if s.audit != nil {
				if err := s.audit.Record(
					member.ID,
					"member_login",
					"success",
					MemberSecurityActor{Type: "member", ID: strconv.FormatUint(member.ID, 10)},
					nil,
				); err != nil {
					return nil, err
				}
			}
			return member, nil
		}
	}

	if err := s.rateLimiter.RecordFailure(
		rateLimitKey,
		s.config.LoginMaxFailures,
		s.config.LoginLockDuration,
	); err != nil {
		return nil, err
	}

	return nil, ErrInvalidMemberCredentials
}

func (s *MemberCredentialsService) RequestPasswordReset(email string) error {
	member, err := s.memberRepository.FindByVerifiedEmail(models.NormalizeEmail(email))
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	raw, err := s.tokenService.Issue(
		member.ID,
		"password_reset",
		s.config.PasswordResetTTL,
		"",
	)
	if err != nil {
		return err
	}

	return s.mailSender.SendPasswordReset(
		member.Email,
		member.Name,
		strings.TrimRight(s.config.BaseURL, "/")+"/password/reset/"+raw,
	)
}

func (s *MemberCredentialsService) ResetPassword(rawToken string, newPassword string) error {
	if err := ValidateMemberPassword(newPassword); err != nil {
		return err
	}
	passwordHash, err := s.hasher.Make(newPassword)
	if err != nil {
		return err
	}

	return s.database.Transaction(func(transaction db.Tx) error {
		token, err := NewMemberTokenService(
			repositories.NewMemberTokenRepository(transaction),
			s.now,
		).Consume(rawToken, "password_reset")
		if err != nil {
			return err
		}
		if err := repositories.NewMemberRepository(transaction).UpdatePasswordHash(
			token.MemberID,
			passwordHash,
		); err != nil {
			return err
		}
		if err := repositories.NewMemberSessionRepository(transaction).RevokeAll(
			token.MemberID,
			"",
			s.currentTime(),
		); err != nil {
			return err
		}
		if s.audit != nil {
			return s.audit.WithTransaction(transaction).Record(
				token.MemberID,
				"password_reset",
				"success",
				MemberSecurityActor{Type: "member", ID: strconv.FormatUint(token.MemberID, 10)},
				nil,
			)
		}
		return nil
	})
}

func (s *MemberCredentialsService) ChangePassword(
	memberID uint64,
	currentPassword string,
	newPassword string,
	currentSessionID string,
) error {
	if err := ValidateMemberPassword(newPassword); err != nil {
		return err
	}
	passwordHash, err := s.hasher.Make(newPassword)
	if err != nil {
		return err
	}
	return s.database.Transaction(func(transaction db.Tx) error {
		member, err := repositories.NewMemberRepository(transaction).FindByID(memberID)
		if err != nil {
			return err
		}
		if member.PasswordHash == nil || !s.hasher.Check(currentPassword, *member.PasswordHash) {
			return ErrInvalidMemberCredentials
		}
		if err := repositories.NewMemberRepository(transaction).UpdatePasswordHash(
			memberID,
			passwordHash,
		); err != nil {
			return err
		}
		if err := repositories.NewMemberSessionRepository(transaction).RevokeAll(
			memberID,
			currentSessionID,
			s.currentTime(),
		); err != nil {
			return err
		}
		if s.audit != nil {
			return s.audit.WithTransaction(transaction).Record(
				memberID,
				"password_changed",
				"success",
				MemberSecurityActor{Type: "member", ID: strconv.FormatUint(memberID, 10)},
				nil,
			)
		}
		return nil
	})
}

func (s *MemberCredentialsService) WithAudit(
	audit *MemberSecurityEventService,
) *MemberCredentialsService {
	s.audit = audit
	return s
}

func (s *MemberCredentialsService) currentTime() time.Time {
	if s.now != nil {
		return s.now().UTC()
	}
	return time.Now().UTC()
}
