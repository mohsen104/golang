// Package auth implements authentication: register, login, token refresh,
// and logout flows on top of users and sessions.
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

// ClientInfo carries request metadata stored on new sessions.
type ClientInfo struct {
	UserAgent string
	IPAddress string
}
