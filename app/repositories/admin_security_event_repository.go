package repositories

import (
	"github.com/goravel/framework/contracts/database/db"

	"goravel/app/models"
)

type AdminSecurityEventRepository struct {
	database db.Tx
}

func NewAdminSecurityEventRepository(database db.Tx) *AdminSecurityEventRepository {
	return &AdminSecurityEventRepository{database: database}
}

func (r *AdminSecurityEventRepository) Create(event *models.AdminSecurityEvent) error {
	id, err := r.database.Table("admin_security_events").InsertGetID(map[string]any{
		"admin_id":    event.AdminID,
		"actor_type":  event.ActorType,
		"actor_id":    event.ActorID,
		"event":       event.Event,
		"result":      event.Result,
		"metadata":    event.Metadata,
		"occurred_at": event.OccurredAt,
	})
	if err != nil {
		return err
	}
	event.ID = uint64(id)
	return nil
}

func (r *AdminSecurityEventRepository) ListByAdminID(adminID uint64) ([]models.AdminSecurityEvent, error) {
	events := make([]models.AdminSecurityEvent, 0)
	err := r.database.Select(
		&events,
		"SELECT * FROM `admin_security_events` WHERE `admin_id` = ? ORDER BY `id`",
		adminID,
	)
	return events, err
}
