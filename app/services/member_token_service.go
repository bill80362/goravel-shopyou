package services

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"
	"unicode/utf8"

	"goravel/app/models"
	"goravel/app/repositories"
)

var (
	ErrInvalidMemberPassword = errors.New("密碼至少 8 碼且必須包含英文字母與數字")
	ErrInvalidMemberToken    = errors.New("驗證連結無效或已過期")
)

type MemberTokenService struct {
	repository *repositories.MemberTokenRepository
	now        func() time.Time
}

func NewMemberTokenService(
	repository *repositories.MemberTokenRepository,
	now func() time.Time,
) *MemberTokenService {
	return &MemberTokenService{
		repository: repository,
		now:        now,
	}
}

func (s *MemberTokenService) Issue(
	memberID uint64,
	purpose string,
	ttl time.Duration,
	payload string,
) (string, error) {
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}

	raw := base64.RawURLEncoding.EncodeToString(random)
	tokenPayload := &payload
	if payload == "" {
		tokenPayload = nil
	}
	now := s.currentTime()
	token := &models.MemberToken{
		MemberID:  memberID,
		Purpose:   purpose,
		TokenHash: HashMemberToken(raw),
		Payload:   tokenPayload,
		ExpiresAt: now.Add(ttl),
		CreatedAt: now,
	}
	if err := s.repository.Create(token); err != nil {
		return "", err
	}

	return raw, nil
}

func (s *MemberTokenService) Consume(raw string, purpose string) (*models.MemberToken, error) {
	token, err := s.Validate(raw, purpose)
	if err != nil {
		return nil, err
	}

	now := s.currentTime()
	consumed, err := s.repository.Consume(token.ID, purpose, now)
	if err != nil {
		return nil, err
	}
	if !consumed {
		return nil, ErrInvalidMemberToken
	}
	token.ConsumedAt = &now

	return token, nil
}

func (s *MemberTokenService) Validate(raw string, purpose string) (*models.MemberToken, error) {
	token, err := s.repository.FindByHash(HashMemberToken(raw))
	if err != nil {
		return nil, ErrInvalidMemberToken
	}

	now := s.currentTime()
	if token.Purpose != purpose || token.ConsumedAt != nil || !token.ExpiresAt.After(now) {
		return nil, ErrInvalidMemberToken
	}

	return token, nil
}

func HashMemberToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func ValidateMemberPassword(password string) error {
	if utf8.RuneCountInString(password) < 8 {
		return ErrInvalidMemberPassword
	}

	hasLetter := false
	hasDigit := false
	for _, char := range password {
		switch {
		case char >= 'a' && char <= 'z':
			hasLetter = true
		case char >= 'A' && char <= 'Z':
			hasLetter = true
		case char >= '0' && char <= '9':
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return ErrInvalidMemberPassword
	}

	return nil
}

func (s *MemberTokenService) currentTime() time.Time {
	if s.now == nil {
		return time.Now().UTC()
	}

	return s.now().UTC()
}
