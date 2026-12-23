package models

import (
	"strings"
	"time"
)

type Member struct {
	ID              uint64     `db:"id"`
	Email           string     `db:"email"`
	VerifiedEmail   *string    `db:"verified_email"`
	PasswordHash    *string    `db:"password_hash"`
	Name            string     `db:"name"`
	Phone           *string    `db:"phone"`
	Birthday        *time.Time `db:"birthday"`
	Gender          *string    `db:"gender"`
	EmailVerifiedAt *time.Time `db:"email_verified_at"`
	DisabledAt      *time.Time `db:"disabled_at"`
	AnonymizedAt    *time.Time `db:"anonymized_at"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
}

type MemberIdentity struct {
	ID              uint64    `db:"id"`
	MemberID        uint64    `db:"member_id"`
	Provider        string    `db:"provider"`
	ProviderSubject string    `db:"provider_subject"`
	CreatedAt       time.Time `db:"created_at"`
	UpdatedAt       time.Time `db:"updated_at"`
}

type MemberToken struct {
	ID         uint64     `db:"id"`
	MemberID   uint64     `db:"member_id"`
	Purpose    string     `db:"purpose"`
	TokenHash  string     `db:"token_hash"`
	Payload    *string    `db:"payload"`
	ExpiresAt  time.Time  `db:"expires_at"`
	ConsumedAt *time.Time `db:"consumed_at"`
	CreatedAt  time.Time  `db:"created_at"`
}

type MemberSession struct {
	ID           uint64     `db:"id"`
	SessionID    string     `db:"session_id"`
	MemberID     uint64     `db:"member_id"`
	Remember     bool       `db:"remember"`
	LastActivity time.Time  `db:"last_activity"`
	ExpiresAt    time.Time  `db:"expires_at"`
	RevokedAt    *time.Time `db:"revoked_at"`
	CreatedAt    time.Time  `db:"created_at"`
}

type MemberRateLimit struct {
	ID              uint64     `db:"id"`
	KeyHash         string     `db:"key_hash"`
	Attempts        uint64     `db:"attempts"`
	WindowStartedAt time.Time  `db:"window_started_at"`
	WindowEndsAt    time.Time  `db:"window_ends_at"`
	LockedUntil     *time.Time `db:"locked_until"`
	UpdatedAt       time.Time  `db:"updated_at"`
}

type MemberSecurityEvent struct {
	ID         uint64    `db:"id"`
	MemberID   *uint64   `db:"member_id"`
	ActorType  string    `db:"actor_type"`
	ActorID    *string   `db:"actor_id"`
	Event      string    `db:"event"`
	Result     string    `db:"result"`
	Metadata   string    `db:"metadata"`
	OccurredAt time.Time `db:"occurred_at"`
}

func NormalizeEmail(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
