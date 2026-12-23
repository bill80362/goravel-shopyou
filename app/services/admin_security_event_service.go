package services

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/goravel/framework/contracts/database/db"

	"goravel/app/models"
	"goravel/app/repositories"
)

type AdminSecurityActor struct {
	Type string
	ID   string
}

type AdminSecurityEventService struct {
	repository *repositories.AdminSecurityEventRepository
	now        func() time.Time
}

func NewAdminSecurityEventService(
	repository *repositories.AdminSecurityEventRepository,
	now ...func() time.Time,
) *AdminSecurityEventService {
	service := &AdminSecurityEventService{repository: repository}
	if len(now) > 0 {
		service.now = now[0]
	}
	return service
}

func (s *AdminSecurityEventService) Record(
	adminID uint64,
	event string,
	result string,
	actor AdminSecurityActor,
	metadata map[string]any,
) error {
	safeMetadata, err := json.Marshal(sanitizeAdminSecurityMetadata(metadata))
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
	record := &models.AdminSecurityEvent{
		AdminID:    &adminID,
		ActorType:  actorType,
		ActorID:    actorIDValue,
		Event:      event,
		Result:     result,
		Metadata:   string(safeMetadata),
		OccurredAt: s.currentTime(),
	}
	return s.repository.Create(record)
}

func (s *AdminSecurityEventService) RecordAnonymous(
	event string,
	result string,
	actor AdminSecurityActor,
	metadata map[string]any,
) error {
	safeMetadata, err := json.Marshal(sanitizeAdminSecurityMetadata(metadata))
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
		actorType = "anonymous"
	}
	record := &models.AdminSecurityEvent{
		ActorType:  actorType,
		ActorID:    actorIDValue,
		Event:      event,
		Result:     result,
		Metadata:   string(safeMetadata),
		OccurredAt: s.currentTime(),
	}
	return s.repository.Create(record)
}

func sanitizeAdminSecurityMetadata(value map[string]any) map[string]any {
	safe := make(map[string]any, len(value))
	for key, item := range value {
		lowerKey := strings.ToLower(key)
		if strings.Contains(lowerKey, "password") ||
			strings.Contains(lowerKey, "hash") ||
			strings.Contains(lowerKey, "session") ||
			strings.Contains(lowerKey, "cookie") ||
			strings.Contains(lowerKey, "csrf") ||
			strings.Contains(lowerKey, "token") ||
			strings.Contains(lowerKey, "secret") ||
			strings.Contains(lowerKey, "credential") {
			continue
		}
		safe[key] = sanitizeAdminSecurityValue(item)
	}
	return safe
}

func sanitizeAdminSecurityValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return sanitizeAdminSecurityMetadata(typed)
	case []any:
		result := make([]any, 0, len(typed))
		for _, item := range typed {
			result = append(result, sanitizeAdminSecurityValue(item))
		}
		return result
	default:
		return value
	}
}

func (s *AdminSecurityEventService) WithTransaction(transaction db.Tx) *AdminSecurityEventService {
	return NewAdminSecurityEventService(
		repositories.NewAdminSecurityEventRepository(transaction),
		s.now,
	)
}

func (s *AdminSecurityEventService) currentTime() time.Time {
	if s.now != nil {
		return s.now().UTC()
	}
	return time.Now().UTC()
}
