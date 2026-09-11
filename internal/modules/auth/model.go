// Package auth implements authentication: register, login, token refresh,
// logout, and password reset flows on top of users and sessions.
package auth

import (
	"time"

	"github.com/google/uuid"
)

// Session is the domain entity for a refresh-token session.
type Session struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	RefreshTokenHash string
	UserAgent        *string
	IPAddress        *string
	ExpiresAt        time.Time
	RevokedAt        *time.Time
	ReplacedBy       *uuid.UUID
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// IsRevoked reports whether the session has been revoked.
func (s Session) IsRevoked() bool {
	return s.RevokedAt != nil
}

// IsExpired reports whether the session has passed its expiry time.
func (s Session) IsExpired(now time.Time) bool {
	return !s.ExpiresAt.After(now)
}

// PasswordResetToken is the domain entity for a one-time password reset.
type PasswordResetToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}

// IsUsed reports whether the reset token has already been consumed.
func (t PasswordResetToken) IsUsed() bool {
	return t.UsedAt != nil
}

// IsExpired reports whether the reset token has passed its expiry time.
func (t PasswordResetToken) IsExpired(now time.Time) bool {
	return !t.ExpiresAt.After(now)
}

// ClientInfo carries request metadata stored on new sessions.
type ClientInfo struct {
	UserAgent string
	IPAddress string
}
