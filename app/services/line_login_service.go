package services

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/goravel/framework/contracts/database/db"

	"goravel/app/models"
	"goravel/app/repositories"
)

var ErrLineIdentityConflict = errors.New("LINE 身分綁定衝突")

type LineLoginResult struct {
	Member          *models.Member
	SessionEligible bool
}

type LineLoginService struct {
	database     db.DB
	memberRepo   *repositories.MemberRepository
	identityRepo *repositories.MemberIdentityRepository
	tokenService *MemberTokenService
	mailSender   MemberMailSender
	baseURL      string
	audit        *MemberSecurityEventService
}

func NewLineLoginService(
	database db.DB,
	memberRepo *repositories.MemberRepository,
	identityRepo *repositories.MemberIdentityRepository,
	tokenService *MemberTokenService,
	mailSender MemberMailSender,
	baseURL string,
) *LineLoginService {
	return &LineLoginService{
		database:     database,
		memberRepo:   memberRepo,
		identityRepo: identityRepo,
		tokenService: tokenService,
		mailSender:   mailSender,
		baseURL:      baseURL,
	}
}

func (s *LineLoginService) Complete(profile *LineProfile) (*LineLoginResult, error) {
	if profile == nil || strings.TrimSpace(profile.Subject) == "" {
		return nil, ErrLineOAuthUnavailable
	}
	identity, err := s.identityRepo.Find("line", profile.Subject)
	switch {
	case err == nil:
		member, err := s.memberRepo.FindByID(identity.MemberID)
		if err != nil {
			return nil, err
		}
		if member.DisabledAt != nil || member.AnonymizedAt != nil {
			return nil, ErrLineOAuthUnavailable
		}
		if s.audit != nil {
			if err := s.audit.Record(
				member.ID,
				"line_login",
				"success",
				MemberSecurityActor{Type: "system", ID: "line"},
				map[string]any{"provider": "line"},
			); err != nil {
				return nil, err
			}
		}
		return &LineLoginResult{Member: member, SessionEligible: true}, nil
	case !errors.Is(err, sql.ErrNoRows):
		return nil, err
	}

	email := models.NormalizeEmail(profile.Email)
	if email != "" {
		existing, err := s.memberRepo.FindByVerifiedEmail(email)
		switch {
		case err == nil:
			return s.requestBindingVerification(existing, profile.Subject)
		case !errors.Is(err, sql.ErrNoRows):
			return nil, err
		}
	}

	member := &models.Member{
		Email: email,
		Name:  strings.TrimSpace(profile.Name),
	}
	if member.Name == "" {
		member.Name = "LINE 會員"
	}
	err = s.database.Transaction(func(transaction db.Tx) error {
		transactionMemberRepo := repositories.NewMemberRepository(transaction)
		transactionIdentityRepo := repositories.NewMemberIdentityRepository(transaction)
		if err := transactionMemberRepo.Create(member); err != nil {
			return err
		}
		return transactionIdentityRepo.Create(&models.MemberIdentity{
			MemberID:        member.ID,
			Provider:        "line",
			ProviderSubject: profile.Subject,
		})
	})
	if err != nil {
		return nil, err
	}
	if email != "" {
		if err := s.sendEmailVerification(member); err != nil {
			return nil, err
		}
	}

	return &LineLoginResult{Member: member, SessionEligible: true}, nil
}

func (s *LineLoginService) VerifyLineBinding(rawToken string) error {
	token, err := s.tokenService.Consume(rawToken, "line_binding")
	if err != nil {
		return err
	}
	payload := struct {
		ProviderSubject string `json:"provider_subject"`
	}{}
	if token.Payload == nil || json.Unmarshal([]byte(*token.Payload), &payload) != nil ||
		payload.ProviderSubject == "" {
		return ErrLineIdentityConflict
	}

	if err := s.database.Transaction(func(transaction db.Tx) error {
		identityRepository := repositories.NewMemberIdentityRepository(transaction)
		if err := identityRepository.Create(&models.MemberIdentity{
			MemberID:        token.MemberID,
			Provider:        "line",
			ProviderSubject: payload.ProviderSubject,
		}); err != nil {
			return err
		}
		if s.audit != nil {
			return s.audit.WithTransaction(transaction).Record(
				token.MemberID,
				"line_identity_linked",
				"success",
				MemberSecurityActor{Type: "system", ID: "line"},
				map[string]any{"provider": "line"},
			)
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

func (s *LineLoginService) requestBindingVerification(
	member *models.Member,
	subject string,
) (*LineLoginResult, error) {
	payload, err := json.Marshal(map[string]string{"provider_subject": subject})
	if err != nil {
		return nil, err
	}
	raw, err := s.tokenService.Issue(
		member.ID,
		"line_binding",
		time.Hour,
		string(payload),
	)
	if err != nil {
		return nil, err
	}
	if err := s.mailSender.SendEmailVerification(
		member.Email,
		member.Name,
		strings.TrimRight(s.baseURL, "/")+"/line/bind/"+raw,
	); err != nil {
		return nil, err
	}

	return &LineLoginResult{Member: member, SessionEligible: false}, nil
}

func (s *LineLoginService) sendEmailVerification(member *models.Member) error {
	raw, err := s.tokenService.Issue(
		member.ID,
		"email_verification",
		24*time.Hour,
		verificationPayload(member.Email),
	)
	if err != nil {
		return err
	}
	return s.mailSender.SendEmailVerification(
		member.Email,
		member.Name,
		strings.TrimRight(s.baseURL, "/")+"/email/verify/"+raw,
	)
}

func (s *LineLoginService) WithAudit(audit *MemberSecurityEventService) *LineLoginService {
	s.audit = audit
	return s
}
