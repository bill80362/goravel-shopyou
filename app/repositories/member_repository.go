package repositories

import (
	"time"

	"github.com/goravel/framework/contracts/database/db"

	"goravel/app/models"
)

type MemberRepository struct {
	database db.Tx
}

func NewMemberRepository(database db.Tx) *MemberRepository {
	return &MemberRepository{database: database}
}

func (r *MemberRepository) Create(member *models.Member) error {
	now := time.Now().UTC()
	if member.CreatedAt.IsZero() {
		member.CreatedAt = now
	}
	if member.UpdatedAt.IsZero() {
		member.UpdatedAt = now
	}
	member.Email = models.NormalizeEmail(member.Email)
	if member.VerifiedEmail != nil {
		normalized := models.NormalizeEmail(*member.VerifiedEmail)
		member.VerifiedEmail = &normalized
	}

	id, err := r.database.Table("members").InsertGetID(map[string]any{
		"email":             member.Email,
		"verified_email":    member.VerifiedEmail,
		"password_hash":     member.PasswordHash,
		"name":              member.Name,
		"phone":             member.Phone,
		"birthday":          member.Birthday,
		"gender":            member.Gender,
		"email_verified_at": member.EmailVerifiedAt,
		"disabled_at":       member.DisabledAt,
		"anonymized_at":     member.AnonymizedAt,
		"created_at":        member.CreatedAt,
		"updated_at":        member.UpdatedAt,
	})
	if err != nil {
		return err
	}
	member.ID = uint64(id)

	return nil
}

func (r *MemberRepository) FindByID(id uint64) (*models.Member, error) {
	member := &models.Member{}
	err := r.database.Select(member, "SELECT * FROM `members` WHERE `id` = ?", id)
	return member, err
}

func (r *MemberRepository) FindByVerifiedEmail(email string) (*models.Member, error) {
	member := &models.Member{}
	err := r.database.Select(
		member,
		"SELECT * FROM `members` WHERE `verified_email` = ?",
		models.NormalizeEmail(email),
	)
	return member, err
}

func (r *MemberRepository) FindLoginCandidates(email string) ([]models.Member, error) {
	members := make([]models.Member, 0)
	err := r.database.Select(
		&members,
		"SELECT * FROM `members` WHERE `email` = ? OR `verified_email` = ? "+
			"ORDER BY (`verified_email` IS NOT NULL) DESC, `id`",
		models.NormalizeEmail(email),
		models.NormalizeEmail(email),
	)
	return members, err
}

func (r *MemberRepository) FindPendingByEmail(email string) (*models.Member, error) {
	member := &models.Member{}
	err := r.database.Select(
		member,
		"SELECT * FROM `members` WHERE `email` = ? AND `verified_email` IS NULL "+
			"AND `disabled_at` IS NULL AND `anonymized_at` IS NULL ORDER BY `id` LIMIT 1",
		models.NormalizeEmail(email),
	)
	return member, err
}

func (r *MemberRepository) MarkEmailVerified(id uint64, email string, verifiedAt time.Time) error {
	_, err := r.database.Update(
		"UPDATE `members` SET `email` = ?, `verified_email` = ?, `email_verified_at` = ?, `updated_at` = ? WHERE `id` = ?",
		models.NormalizeEmail(email),
		models.NormalizeEmail(email),
		verifiedAt,
		verifiedAt,
		id,
	)
	return err
}

func (r *MemberRepository) MarkPendingEmailVerified(
	id uint64,
	email string,
	verifiedAt time.Time,
) (bool, error) {
	result, err := r.database.Update(
		"UPDATE `members` SET `email` = ?, `verified_email` = ?, `email_verified_at` = ?, `updated_at` = ? "+
			"WHERE `id` = ? AND `email` = ? AND (`verified_email` IS NULL OR `verified_email` <> ?)",
		models.NormalizeEmail(email),
		models.NormalizeEmail(email),
		verifiedAt,
		verifiedAt,
		id,
		models.NormalizeEmail(email),
		models.NormalizeEmail(email),
	)
	if err != nil {
		return false, err
	}
	return result.RowsAffected == 1, nil
}

func (r *MemberRepository) UpdatePasswordHash(id uint64, passwordHash string) error {
	_, err := r.database.Update(
		"UPDATE `members` SET `password_hash` = ?, `updated_at` = ? WHERE `id` = ?",
		passwordHash,
		time.Now().UTC(),
		id,
	)
	return err
}

func (r *MemberRepository) UpdateProfile(
	id uint64,
	name string,
	phone string,
	birthday *time.Time,
	gender *string,
	updatedAt time.Time,
) error {
	_, err := r.database.Update(
		"UPDATE `members` SET `name` = ?, `phone` = ?, `birthday` = ?, `gender` = ?, `updated_at` = ? WHERE `id` = ?",
		name,
		phone,
		birthday,
		gender,
		updatedAt,
		id,
	)
	return err
}

func (r *MemberRepository) SetPendingEmail(id uint64, email string, updatedAt time.Time) error {
	_, err := r.database.Update(
		"UPDATE `members` SET `email` = ?, `updated_at` = ? WHERE `id` = ?",
		models.NormalizeEmail(email),
		updatedAt,
		id,
	)
	return err
}

func (r *MemberRepository) SetDisabledAt(id uint64, disabledAt *time.Time) error {
	_, err := r.database.Update(
		"UPDATE `members` SET `disabled_at` = ?, `updated_at` = ? WHERE `id` = ?",
		disabledAt,
		time.Now().UTC(),
		id,
	)
	return err
}

func (r *MemberRepository) Anonymize(
	id uint64,
	email string,
	name string,
	anonymizedAt time.Time,
) error {
	_, err := r.database.Update(
		"UPDATE `members` SET `email` = ?, `verified_email` = NULL, `password_hash` = NULL, "+
			"`name` = ?, `phone` = NULL, `birthday` = NULL, `gender` = NULL, "+
			"`email_verified_at` = NULL, `disabled_at` = ?, `anonymized_at` = ?, `updated_at` = ? "+
			"WHERE `id` = ?",
		email,
		name,
		anonymizedAt,
		anonymizedAt,
		anonymizedAt,
		id,
	)
	return err
}

type MemberIdentityRepository struct {
	database db.Tx
}

func NewMemberIdentityRepository(database db.Tx) *MemberIdentityRepository {
	return &MemberIdentityRepository{database: database}
}

func (r *MemberIdentityRepository) Create(identity *models.MemberIdentity) error {
	now := time.Now().UTC()
	if identity.CreatedAt.IsZero() {
		identity.CreatedAt = now
	}
	if identity.UpdatedAt.IsZero() {
		identity.UpdatedAt = now
	}

	id, err := r.database.Table("member_identities").InsertGetID(map[string]any{
		"member_id":        identity.MemberID,
		"provider":         identity.Provider,
		"provider_subject": identity.ProviderSubject,
		"created_at":       identity.CreatedAt,
		"updated_at":       identity.UpdatedAt,
	})
	if err != nil {
		return err
	}
	identity.ID = uint64(id)

	return nil
}

func (r *MemberIdentityRepository) Find(provider string, subject string) (*models.MemberIdentity, error) {
	identity := &models.MemberIdentity{}
	err := r.database.Select(
		identity,
		"SELECT * FROM `member_identities` WHERE `provider` = ? AND `provider_subject` = ?",
		provider,
		subject,
	)
	return identity, err
}

func (r *MemberIdentityRepository) ListProviders(memberID uint64) ([]string, error) {
	providers := make([]string, 0)
	err := r.database.Select(
		&providers,
		"SELECT DISTINCT `provider` FROM `member_identities` WHERE `member_id` = ? ORDER BY `provider`",
		memberID,
	)
	return providers, err
}

func (r *MemberIdentityRepository) DeleteByMemberID(memberID uint64) error {
	_, err := r.database.Delete(
		"DELETE FROM `member_identities` WHERE `member_id` = ?",
		memberID,
	)
	return err
}

type MemberTokenRepository struct {
	database db.Tx
}

func NewMemberTokenRepository(database db.Tx) *MemberTokenRepository {
	return &MemberTokenRepository{database: database}
}

func (r *MemberTokenRepository) Create(token *models.MemberToken) error {
	if token.CreatedAt.IsZero() {
		token.CreatedAt = time.Now().UTC()
	}

	id, err := r.database.Table("member_tokens").InsertGetID(map[string]any{
		"member_id":   token.MemberID,
		"purpose":     token.Purpose,
		"token_hash":  token.TokenHash,
		"payload":     token.Payload,
		"expires_at":  token.ExpiresAt,
		"consumed_at": token.ConsumedAt,
		"created_at":  token.CreatedAt,
	})
	if err != nil {
		return err
	}
	token.ID = uint64(id)

	return nil
}

func (r *MemberTokenRepository) FindByHash(hash string) (*models.MemberToken, error) {
	token := &models.MemberToken{}
	err := r.database.Select(token, "SELECT * FROM `member_tokens` WHERE `token_hash` = ?", hash)
	return token, err
}

func (r *MemberTokenRepository) Consume(id uint64, purpose string, now time.Time) (bool, error) {
	result, err := r.database.Update(
		"UPDATE `member_tokens` SET `consumed_at` = ? "+
			"WHERE `id` = ? AND `purpose` = ? AND `consumed_at` IS NULL AND `expires_at` > ?",
		now,
		id,
		purpose,
		now,
	)
	if err != nil {
		return false, err
	}

	return result.RowsAffected == 1, nil
}

func (r *MemberTokenRepository) DeleteByMemberID(memberID uint64) error {
	_, err := r.database.Delete(
		"DELETE FROM `member_tokens` WHERE `member_id` = ?",
		memberID,
	)
	return err
}

type MemberSessionRepository struct {
	database db.Tx
}

func NewMemberSessionRepository(database db.Tx) *MemberSessionRepository {
	return &MemberSessionRepository{database: database}
}

func (r *MemberSessionRepository) Create(session *models.MemberSession) error {
	if session.CreatedAt.IsZero() {
		session.CreatedAt = time.Now().UTC()
	}

	id, err := r.database.Table("member_sessions").InsertGetID(map[string]any{
		"session_id":    session.SessionID,
		"member_id":     session.MemberID,
		"remember":      session.Remember,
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

func (r *MemberSessionRepository) FindBySessionID(sessionID string) (*models.MemberSession, error) {
	session := &models.MemberSession{}
	err := r.database.Select(session, "SELECT * FROM `member_sessions` WHERE `session_id` = ?", sessionID)
	return session, err
}

func (r *MemberSessionRepository) RevokeAll(
	memberID uint64,
	exceptSessionID string,
	revokedAt time.Time,
) error {
	query := "UPDATE `member_sessions` SET `revoked_at` = ? WHERE `member_id` = ? " +
		"AND `revoked_at` IS NULL"
	args := []any{revokedAt, memberID}
	if exceptSessionID != "" {
		query += " AND `session_id` <> ?"
		args = append(args, exceptSessionID)
	}
	_, err := r.database.Update(query, args...)
	return err
}

func (r *MemberSessionRepository) Touch(
	sessionID string,
	lastActivity time.Time,
	expiresAt time.Time,
) (bool, error) {
	result, err := r.database.Update(
		"UPDATE `member_sessions` SET `last_activity` = ?, `expires_at` = ? "+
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

func (r *MemberSessionRepository) Revoke(sessionID string, revokedAt time.Time) error {
	_, err := r.database.Update(
		"UPDATE `member_sessions` SET `revoked_at` = ? "+
			"WHERE `session_id` = ? AND `revoked_at` IS NULL",
		revokedAt,
		sessionID,
	)
	return err
}

func (r *MemberSessionRepository) DeleteByMemberID(memberID uint64) error {
	_, err := r.database.Delete(
		"DELETE FROM `member_sessions` WHERE `member_id` = ?",
		memberID,
	)
	return err
}

type MemberRateLimitRepository struct {
	database db.DB
}

func NewMemberRateLimitRepository(database db.DB) *MemberRateLimitRepository {
	return &MemberRateLimitRepository{database: database}
}

func (r *MemberRateLimitRepository) Create(rateLimit *models.MemberRateLimit) error {
	if rateLimit.UpdatedAt.IsZero() {
		rateLimit.UpdatedAt = time.Now().UTC()
	}

	id, err := r.database.Table("member_rate_limits").InsertGetID(map[string]any{
		"key_hash":          rateLimit.KeyHash,
		"attempts":          rateLimit.Attempts,
		"window_started_at": rateLimit.WindowStartedAt,
		"window_ends_at":    rateLimit.WindowEndsAt,
		"locked_until":      rateLimit.LockedUntil,
		"updated_at":        rateLimit.UpdatedAt,
	})
	if err != nil {
		return err
	}
	rateLimit.ID = uint64(id)

	return nil
}

func (r *MemberRateLimitRepository) FindByHash(hash string) (*models.MemberRateLimit, error) {
	rateLimit := &models.MemberRateLimit{}
	err := r.database.Select(rateLimit, "SELECT * FROM `member_rate_limits` WHERE `key_hash` = ?", hash)
	return rateLimit, err
}

func (r *MemberRateLimitRepository) IncrementWindow(
	hash string,
	now time.Time,
	window time.Duration,
) (uint64, error) {
	returnValue := uint64(0)
	err := r.database.Transaction(func(transaction db.Tx) error {
		err := transaction.Statement(
			"INSERT INTO `member_rate_limits` "+
				"(`key_hash`, `attempts`, `window_started_at`, `window_ends_at`, `updated_at`) "+
				"VALUES (?, 1, ?, ?, ?) "+
				"ON DUPLICATE KEY UPDATE "+
				"`attempts` = IF(`window_ends_at` <= ?, 1, `attempts` + 1), "+
				"`window_started_at` = IF(`window_ends_at` <= ?, ?, `window_started_at`), "+
				"`window_ends_at` = IF(`window_ends_at` <= ?, ?, `window_ends_at`), "+
				"`updated_at` = ?",
			hash,
			now,
			now.Add(window),
			now,
			now,
			now,
			now,
			now,
			now.Add(window),
			now,
		)
		if err != nil {
			return err
		}
		rateLimit := &models.MemberRateLimit{}
		if err := transaction.Select(
			rateLimit,
			"SELECT * FROM `member_rate_limits` WHERE `key_hash` = ? FOR UPDATE",
			hash,
		); err != nil {
			return err
		}
		returnValue = rateLimit.Attempts
		return nil
	})

	return returnValue, err
}

func (r *MemberRateLimitRepository) Lock(hash string, lockedUntil time.Time) error {
	_, err := r.database.Update(
		"UPDATE `member_rate_limits` SET `locked_until` = ?, `updated_at` = ? WHERE `key_hash` = ?",
		lockedUntil,
		lockedUntil,
		hash,
	)
	return err
}

func (r *MemberRateLimitRepository) LockedUntil(hash string) (*time.Time, error) {
	rateLimit := &models.MemberRateLimit{}
	if err := r.database.Select(
		rateLimit,
		"SELECT * FROM `member_rate_limits` WHERE `key_hash` = ?",
		hash,
	); err != nil {
		return nil, err
	}

	return rateLimit.LockedUntil, nil
}

func (r *MemberRateLimitRepository) Clear(hash string) error {
	_, err := r.database.Delete("DELETE FROM `member_rate_limits` WHERE `key_hash` = ?", hash)
	return err
}

type MemberSecurityEventRepository struct {
	database db.Tx
}

func NewMemberSecurityEventRepository(database db.Tx) *MemberSecurityEventRepository {
	return &MemberSecurityEventRepository{database: database}
}

func (r *MemberSecurityEventRepository) Create(event *models.MemberSecurityEvent) error {
	id, err := r.database.Table("member_security_events").InsertGetID(map[string]any{
		"member_id":   event.MemberID,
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

func (r *MemberSecurityEventRepository) ListByMemberID(
	memberID uint64,
) ([]models.MemberSecurityEvent, error) {
	events := make([]models.MemberSecurityEvent, 0)
	err := r.database.Select(
		&events,
		"SELECT * FROM `member_security_events` WHERE `member_id` = ? ORDER BY `id`",
		memberID,
	)
	return events, err
}
