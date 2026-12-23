package services

import (
	"database/sql"
	"errors"
	"net/mail"
	"strconv"
	"strings"
	"time"

	contracthash "github.com/goravel/framework/contracts/hash"

	"goravel/app/models"
	"goravel/app/repositories"
)

var ErrMemberEmailInUse = errors.New("email 無法使用")

type UpdateMemberProfileInput struct {
	Name     string
	Phone    string
	Birthday *time.Time
	Gender   string
}

type MemberIdentityService struct {
	memberRepository  *repositories.MemberRepository
	tokenService      *MemberTokenService
	sessionRepository *repositories.MemberSessionRepository
	mailSender        MemberMailSender
	hasher            contracthash.Hash
	baseURL           string
	emailTTL          time.Duration
	now               func() time.Time
	audit             *MemberSecurityEventService
}

func NewMemberIdentityService(
	memberRepository *repositories.MemberRepository,
	tokenService *MemberTokenService,
	sessionRepository *repositories.MemberSessionRepository,
	mailSender MemberMailSender,
	hasher contracthash.Hash,
	baseURL string,
	emailTTL time.Duration,
	now func() time.Time,
) *MemberIdentityService {
	return &MemberIdentityService{
		memberRepository:  memberRepository,
		tokenService:      tokenService,
		sessionRepository: sessionRepository,
		mailSender:        mailSender,
		hasher:            hasher,
		baseURL:           baseURL,
		emailTTL:          emailTTL,
		now:               now,
	}
}

func (s *MemberIdentityService) UpdateProfile(
	memberID uint64,
	input UpdateMemberProfileInput,
) (*models.Member, error) {
	name := strings.TrimSpace(input.Name)
	phone := strings.TrimSpace(input.Phone)
	if name == "" || phone == "" {
		return nil, ErrInvalidMemberRegistration
	}
	gender := strings.TrimSpace(input.Gender)
	var genderValue *string
	if gender != "" {
		genderValue = &gender
	}
	if err := s.memberRepository.UpdateProfile(
		memberID,
		name,
		phone,
		input.Birthday,
		genderValue,
		s.currentTime(),
	); err != nil {
		return nil, err
	}

	member, err := s.memberRepository.FindByID(memberID)
	if err != nil {
		return nil, err
	}
	if err := s.recordAudit(memberID, "profile_updated", "success", nil); err != nil {
		return nil, err
	}
	return member, nil
}

func (s *MemberIdentityService) RequestEmailChange(memberID uint64, email string) error {
	normalized := models.NormalizeEmail(email)
	parsed, err := mail.ParseAddress(normalized)
	if err != nil || parsed.Address != normalized {
		return ErrInvalidMemberRegistration
	}
	existing, err := s.memberRepository.FindByVerifiedEmail(normalized)
	switch {
	case err == nil && existing.ID != memberID:
		return ErrMemberEmailInUse
	case err != nil && !errors.Is(err, sql.ErrNoRows):
		return err
	}

	member, err := s.memberRepository.FindByID(memberID)
	if err != nil {
		return err
	}
	if member.AnonymizedAt != nil || member.DisabledAt != nil {
		return ErrInvalidMemberCredentials
	}
	if err := s.memberRepository.SetPendingEmail(memberID, normalized, s.currentTime()); err != nil {
		return err
	}
	raw, err := s.tokenService.Issue(
		memberID,
		"email_verification",
		s.emailTTL,
		verificationPayload(normalized),
	)
	if err != nil {
		return err
	}

	if err := s.mailSender.SendEmailVerification(
		normalized,
		member.Name,
		strings.TrimRight(s.baseURL, "/")+"/email/verify/"+raw,
	); err != nil {
		return err
	}
	return s.recordAudit(memberID, "email_change_requested", "success", nil)
}

func (s *MemberIdentityService) Reauthenticate(memberID uint64, password string) error {
	member, err := s.memberRepository.FindByID(memberID)
	if err != nil {
		return err
	}
	if member.PasswordHash == nil || !s.hasher.Check(password, *member.PasswordHash) {
		return ErrInvalidMemberCredentials
	}

	return nil
}

func (s *MemberIdentityService) Disable(memberID uint64) error {
	now := s.currentTime()
	if err := s.memberRepository.SetDisabledAt(memberID, &now); err != nil {
		return err
	}
	if err := s.sessionRepository.RevokeAll(memberID, "", now); err != nil {
		return err
	}
	return s.recordAudit(memberID, "member_disabled", "success", nil)
}

func (s *MemberIdentityService) Enable(memberID uint64) error {
	if err := s.memberRepository.SetDisabledAt(memberID, nil); err != nil {
		return err
	}
	return s.recordAudit(memberID, "member_enabled", "success", nil)
}

func (s *MemberIdentityService) WithAudit(audit *MemberSecurityEventService) *MemberIdentityService {
	s.audit = audit
	return s
}

func (s *MemberIdentityService) recordAudit(
	memberID uint64,
	event string,
	result string,
	metadata map[string]any,
) error {
	if s.audit == nil {
		return nil
	}
	return s.audit.Record(
		memberID,
		event,
		result,
		MemberSecurityActor{Type: "member", ID: strconv.FormatUint(memberID, 10)},
		metadata,
	)
}

func (s *MemberIdentityService) currentTime() time.Time {
	if s.now != nil {
		return s.now().UTC()
	}
	return time.Now().UTC()
}
