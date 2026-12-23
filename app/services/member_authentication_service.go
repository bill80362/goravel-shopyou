package services

import (
	"encoding/json"
	"errors"
	"net/mail"
	"strings"
	"time"

	contracthash "github.com/goravel/framework/contracts/hash"

	"goravel/app/models"
	"goravel/app/repositories"
)

var ErrInvalidMemberRegistration = errors.New("請確認會員資料")

type RegisterMemberInput struct {
	Email          string
	Password       string
	Name           string
	Phone          string
	Birthday       *time.Time
	Gender         string
	RecaptchaToken string
}

type MemberAuthenticationConfig struct {
	BaseURL                string
	EmailVerificationTTL   time.Duration
	RegisterHourlyLimit    uint64
	VerificationCooldown   time.Duration
	VerificationDailyLimit uint64
}

type MemberAuthenticationService struct {
	memberRepository *repositories.MemberRepository
	tokenService     *MemberTokenService
	mailSender       MemberMailSender
	rateLimiter      *MemberRateLimiter
	hasher           contracthash.Hash
	config           MemberAuthenticationConfig
	recaptcha        *RecaptchaService
}

func NewMemberAuthenticationService(
	memberRepository *repositories.MemberRepository,
	tokenService *MemberTokenService,
	mailSender MemberMailSender,
	rateLimiter *MemberRateLimiter,
	hasher contracthash.Hash,
	config MemberAuthenticationConfig,
	recaptcha ...*RecaptchaService,
) *MemberAuthenticationService {
	service := &MemberAuthenticationService{
		memberRepository: memberRepository,
		tokenService:     tokenService,
		mailSender:       mailSender,
		rateLimiter:      rateLimiter,
		hasher:           hasher,
		config:           config,
	}
	if len(recaptcha) > 0 {
		service.recaptcha = recaptcha[0]
	}
	return service
}

func (s *MemberAuthenticationService) Register(
	input RegisterMemberInput,
	clientIP string,
) (*models.Member, error) {
	allowed, err := s.rateLimiter.Allow(
		"register:"+clientIP,
		s.config.RegisterHourlyLimit,
		time.Hour,
	)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrMemberRateLimited
	}
	if err := s.evaluateRecaptcha("register", input.RecaptchaToken, clientIP); err != nil {
		return nil, err
	}
	if err := s.validateRegistration(input); err != nil {
		return nil, err
	}

	passwordHash, err := s.hasher.Make(input.Password)
	if err != nil {
		return nil, err
	}
	phone := strings.TrimSpace(input.Phone)
	gender := strings.TrimSpace(input.Gender)
	var genderValue *string
	if gender != "" {
		genderValue = &gender
	}
	member := &models.Member{
		Email:        models.NormalizeEmail(input.Email),
		PasswordHash: &passwordHash,
		Name:         strings.TrimSpace(input.Name),
		Phone:        &phone,
		Birthday:     input.Birthday,
		Gender:       genderValue,
	}
	if err := s.memberRepository.Create(member); err != nil {
		return nil, err
	}
	if err := s.sendEmailVerification(member); err != nil {
		return nil, err
	}

	return member, nil
}

func (s *MemberAuthenticationService) VerifyEmail(rawToken string) error {
	token, err := s.tokenService.Validate(rawToken, "email_verification")
	if err != nil {
		return err
	}
	targetEmail, err := verificationTargetEmail(token)
	if err != nil {
		return err
	}
	member, err := s.memberRepository.FindByID(token.MemberID)
	if err != nil {
		return err
	}
	if member.Email != targetEmail {
		return ErrInvalidMemberToken
	}
	if _, err := s.tokenService.Consume(rawToken, "email_verification"); err != nil {
		return err
	}

	updated, err := s.memberRepository.MarkPendingEmailVerified(
		member.ID,
		targetEmail,
		time.Now().UTC(),
	)
	if err != nil {
		return err
	}
	if !updated {
		return ErrInvalidMemberToken
	}
	return nil
}

func (s *MemberAuthenticationService) RequestEmailVerification(email string) error {
	normalized := models.NormalizeEmail(email)
	allowed, err := s.rateLimiter.Allow(
		"verification-cooldown:"+normalized,
		1,
		s.config.VerificationCooldown,
	)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrMemberRateLimited
	}
	allowed, err = s.rateLimiter.Allow(
		"verification-daily:"+normalized,
		s.config.VerificationDailyLimit,
		24*time.Hour,
	)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrMemberRateLimited
	}

	member, err := s.memberRepository.FindPendingByEmail(normalized)
	if err != nil {
		return nil
	}

	return s.sendEmailVerification(member)
}

func (s *MemberAuthenticationService) evaluateRecaptcha(
	action string,
	token string,
	remoteIP string,
) error {
	if s.recaptcha == nil {
		return nil
	}
	evaluation, err := s.recaptcha.EvaluateForIP(action, token, remoteIP)
	if err != nil {
		return err
	}
	if !evaluation.Allowed {
		return ErrRecaptchaRejected
	}

	return nil
}

func (s *MemberAuthenticationService) sendEmailVerification(member *models.Member) error {
	raw, err := s.tokenService.Issue(
		member.ID,
		"email_verification",
		s.config.EmailVerificationTTL,
		verificationPayload(member.Email),
	)
	if err != nil {
		return err
	}

	return s.mailSender.SendEmailVerification(
		member.Email,
		member.Name,
		strings.TrimRight(s.config.BaseURL, "/")+"/email/verify/"+raw,
	)
}

func verificationPayload(email string) string {
	encoded, _ := json.Marshal(map[string]string{"email": models.NormalizeEmail(email)})
	return string(encoded)
}

func verificationTargetEmail(token *models.MemberToken) (string, error) {
	payload := struct {
		Email string `json:"email"`
	}{}
	if token.Payload == nil || json.Unmarshal([]byte(*token.Payload), &payload) != nil {
		return "", ErrInvalidMemberToken
	}
	target := models.NormalizeEmail(payload.Email)
	if target == "" {
		return "", ErrInvalidMemberToken
	}
	return target, nil
}

func (s *MemberAuthenticationService) validateRegistration(input RegisterMemberInput) error {
	email := models.NormalizeEmail(input.Email)
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return ErrInvalidMemberRegistration
	}
	if err := ValidateMemberPassword(input.Password); err != nil {
		return err
	}
	if strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Phone) == "" {
		return ErrInvalidMemberRegistration
	}

	return nil
}
