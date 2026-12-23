package services

import (
	"goravel/app/models"
	"goravel/app/repositories"
)

type MemberStatus struct {
	MemberID              uint64
	EmailVerified         bool
	Providers             []string
	MissingPurchaseFields []string
	PurchaseEligible      bool
}

type MemberStatusService struct {
	identityRepository *repositories.MemberIdentityRepository
}

func NewMemberStatusService(
	identityRepository *repositories.MemberIdentityRepository,
) *MemberStatusService {
	return &MemberStatusService{identityRepository: identityRepository}
}

func (s *MemberStatusService) Build(member *models.Member) (*MemberStatus, error) {
	providers, err := s.identityRepository.ListProviders(member.ID)
	if err != nil {
		return nil, err
	}
	missing := make([]string, 0, 3)
	if member.VerifiedEmail == nil {
		missing = append(missing, "email")
	}
	if member.Name == "" {
		missing = append(missing, "name")
	}
	if member.Phone == nil || *member.Phone == "" {
		missing = append(missing, "phone")
	}

	return &MemberStatus{
		MemberID:              member.ID,
		EmailVerified:         member.VerifiedEmail != nil,
		Providers:             providers,
		MissingPurchaseFields: missing,
		PurchaseEligible:      len(missing) == 0,
	}, nil
}
