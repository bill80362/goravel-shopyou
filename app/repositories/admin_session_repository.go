package repositories

import (
	"time"

	"github.com/goravel/framework/contracts/database/db"

	"goravel/app/models"
)

type AdminSessionRepository struct {
	database db.Tx
}

func NewAdminSessionRepository(database db.Tx) *AdminSessionRepository {
	return &AdminSessionRepository{database: database}
}

func (r *AdminSessionRepository) Create(session *models.AdminSession) error {
	now := time.Now().UTC()
	if session.CreatedAt.IsZero() {
		session.CreatedAt = now
	}
	id, err := r.database.Table("admin_sessions").InsertGetID(map[string]any{
		"session_id":    session.SessionID,
		"admin_id":      session.AdminID,
		"last_activity": session.LastActivity,
		"expires_at":    session.ExpiresAt,
		"revoked_at":    session.RevokedAt,
		"created_at":    session.CreatedAt,
	})
	if err != nil {
		return err
	}
	session.ID = uint64(id)
	return nil
}

func (r *AdminSessionRepository) FindBySessionID(sessionID string) (*models.AdminSession, error) {
	session := &models.AdminSession{}
	err := r.database.Select(
		session,
		"SELECT * FROM `admin_sessions` WHERE `session_id` = ?",
		sessionID,
	)
	return session, err
}

func (r *AdminSessionRepository) Touch(
	sessionID string,
	lastActivity time.Time,
	expiresAt time.Time,
) (bool, error) {
	result, err := r.database.Update(
		"UPDATE `admin_sessions` SET `last_activity` = ?, `expires_at` = ? "+
			"WHERE `session_id` = ? AND `revoked_at` IS NULL",
		lastActivity,
		expiresAt,
		sessionID,
	)
	if err != nil {
		return false, err
	}
	return result.RowsAffected == 1, nil
}

func (r *AdminSessionRepository) Revoke(sessionID string, revokedAt time.Time) error {
	_, err := r.database.Update(
		"UPDATE `admin_sessions` SET `revoked_at` = ? "+
			"WHERE `session_id` = ? AND `revoked_at` IS NULL",
		revokedAt,
		sessionID,
	)
	return err
}

func (r *AdminSessionRepository) RevokeAll(adminID uint64, revokedAt time.Time) error {
	_, err := r.database.Update(
		"UPDATE `admin_sessions` SET `revoked_at` = ? "+
			"WHERE `admin_id` = ? AND `revoked_at` IS NULL",
		revokedAt,
		adminID,
	)
	return err
}
