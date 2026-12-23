package services

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/goravel/framework/contracts/database/db"

	"goravel/app/models"
	"goravel/app/repositories"
)

type MemberSecurityActor struct {
	Type string
	ID   string
}

type MemberSecurityEventService struct {
	repository *repositories.MemberSecurityEventRepository
	now        func() time.Time
}

func NewMemberSecurityEventService(
	repository *repositories.MemberSecurityEventRepository,
	now ...func() time.Time,
) *MemberSecurityEventService {
	service := &MemberSecurityEventService{repository: repository}
	if len(now) > 0 {
		service.now = now[0]
	}
	return service
}

func (s *MemberSecurityEventService) Record(
	memberID uint64,
	event string,
	result string,
	actor MemberSecurityActor,
	metadata map[string]any,
) error {
	safeMetadata, err := json.Marshal(sanitizeSecurityMetadata(metadata))
	if err != nil {
		return err
	}
	actorID := actor.ID
	var actorIDValue *string
	if actorID != "" {
		actorIDValue = &actorID
	}
	actorType := actor.Type
	if actorType == "" {
		actorType = "system"
	}
	record := &models.MemberSecurityEvent{
		MemberID:   &memberID,
		ActorType:  actorType,
		ActorID:    actorIDValue,
		Event:      event,
		Result:     result,
		Metadata:   string(safeMetadata),
		OccurredAt: s.currentTime(),
	}

	return s.repository.Create(record)
}

func sanitizeSecurityMetadata(value map[string]any) map[string]any {
	safe := make(map[string]any, len(value))
	for key, item := range value {
		lowerKey := strings.ToLower(key)
		if strings.Contains(lowerKey, "password") ||
			strings.Contains(lowerKey, "token") ||
			strings.Contains(lowerKey, "secret") ||
			strings.Contains(lowerKey, "credential") {
			continue
		}
		safe[key] = sanitizeSecurityValue(item)
	}
	return safe
}

func sanitizeSecurityValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return sanitizeSecurityMetadata(typed)
	case []any:
		result := make([]any, 0, len(typed))
		for _, item := range typed {
			result = append(result, sanitizeSecurityValue(item))
		}
		return result
	default:
		return value
	}
}

func (s *MemberSecurityEventService) currentTime() time.Time {
	if s.now != nil {
		return s.now().UTC()
	}
	return time.Now().UTC()
}

func (s *MemberSecurityEventService) WithTransaction(
	transaction db.Tx,
) *MemberSecurityEventService {
	return NewMemberSecurityEventService(
		repositories.NewMemberSecurityEventRepository(transaction),
		s.now,
	)
}
