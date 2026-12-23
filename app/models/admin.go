package models

import (
	"strings"
	"time"
)

type Admin struct {
	ID           uint64    `db:"id"`
	Account      string    `db:"account"`
	PasswordHash string    `db:"password_hash"`
	SingletonKey string    `db:"singleton_key"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

type AdminSession struct {
	ID           uint64     `db:"id"`
	SessionID    string     `db:"session_id"`
	AdminID      uint64     `db:"admin_id"`
	LastActivity time.Time  `db:"last_activity"`
	ExpiresAt    time.Time  `db:"expires_at"`
	RevokedAt    *time.Time `db:"revoked_at"`
	CreatedAt    time.Time  `db:"created_at"`
}

type AdminRateLimit struct {
	ID              uint64     `db:"id"`
	KeyHash         string     `db:"key_hash"`
	Attempts        uint64     `db:"attempts"`
	WindowStartedAt time.Time  `db:"window_started_at"`
	WindowEndsAt    time.Time  `db:"window_ends_at"`
	LockedUntil     *time.Time `db:"locked_until"`
	UpdatedAt       time.Time  `db:"updated_at"`
}

type AdminSecurityEvent struct {
	ID         uint64    `db:"id"`
	AdminID    *uint64   `db:"admin_id"`
	ActorType  string    `db:"actor_type"`
	ActorID    *string   `db:"actor_id"`
	Event      string    `db:"event"`
	Result     string    `db:"result"`
	Metadata   string    `db:"metadata"`
	OccurredAt time.Time `db:"occurred_at"`
}

func NormalizeAdminAccount(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
