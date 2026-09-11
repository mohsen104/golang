package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yourorg/my-golang/internal/platform/database"
	"github.com/yourorg/my-golang/internal/platform/database/sqlc"
)

// ErrSessionNotFound is returned when no session matches the lookup.
var ErrSessionNotFound = errors.New("auth: session not found")

// ErrResetTokenNotFound is returned when no reset token matches the lookup.
var ErrResetTokenNotFound = errors.New("auth: reset token not found")

// SessionRepository defines persistence operations for refresh sessions.
type SessionRepository interface {
	Create(ctx context.Context, s Session) (Session, error)
	GetByID(ctx context.Context, id uuid.UUID) (Session, error)
	GetByRefreshTokenHash(ctx context.Context, hash string) (Session, error)
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]Session, error)
	Revoke(ctx context.Context, id uuid.UUID) (Session, error)
	MarkReplaced(ctx context.Context, id, replacedBy uuid.UUID) (Session, error)
	RevokeAllForUser(ctx context.Context, userID uuid.UUID) error
}

// ResetTokenRepository defines persistence operations for password reset tokens.
type ResetTokenRepository interface {
	Create(ctx context.Context, t PasswordResetToken) (PasswordResetToken, error)
	GetByTokenHash(ctx context.Context, hash string) (PasswordResetToken, error)
	MarkUsed(ctx context.Context, id uuid.UUID) (PasswordResetToken, error)
}

type sessionRepository struct {
	pool *pgxpool.Pool
}

// NewSessionRepository creates a SessionRepository backed by the pool.
func NewSessionRepository(pool *pgxpool.Pool) SessionRepository {
	return &sessionRepository{pool: pool}
}

func (r *sessionRepository) queries(ctx context.Context) *sqlc.Queries {
	return sqlc.New(database.Executor(ctx, r.pool))
}

func (r *sessionRepository) Create(ctx context.Context, s Session) (Session, error) {
	row, err := r.queries(ctx).CreateSession(ctx, sqlc.CreateSessionParams{
		ID:               s.ID,
		UserID:           s.UserID,
		RefreshTokenHash: s.RefreshTokenHash,
		UserAgent:        s.UserAgent,
		IpAddress:        s.IPAddress,
		ExpiresAt:        toTimestamptz(s.ExpiresAt),
	})
	if err != nil {
		return Session{}, fmt.Errorf("auth: failed to create session: %w", err)
	}
	return sessionToDomain(row), nil
}

func (r *sessionRepository) GetByID(ctx context.Context, id uuid.UUID) (Session, error) {
	row, err := r.queries(ctx).GetSessionByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Session{}, ErrSessionNotFound
		}
		return Session{}, fmt.Errorf("auth: failed to get session: %w", err)
	}
	return sessionToDomain(row), nil
}

func (r *sessionRepository) GetByRefreshTokenHash(ctx context.Context, hash string) (Session, error) {
	row, err := r.queries(ctx).GetSessionByRefreshTokenHash(ctx, hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Session{}, ErrSessionNotFound
		}
		return Session{}, fmt.Errorf("auth: failed to get session: %w", err)
	}
	return sessionToDomain(row), nil
}

func (r *sessionRepository) ListByUserID(ctx context.Context, userID uuid.UUID) ([]Session, error) {
	rows, err := r.queries(ctx).ListSessionsByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("auth: failed to list sessions: %w", err)
	}

	sessions := make([]Session, 0, len(rows))
	for _, row := range rows {
		sessions = append(sessions, sessionToDomain(row))
	}
	return sessions, nil
}

func (r *sessionRepository) Revoke(ctx context.Context, id uuid.UUID) (Session, error) {
	row, err := r.queries(ctx).RevokeSession(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Session{}, ErrSessionNotFound
		}
		return Session{}, fmt.Errorf("auth: failed to revoke session: %w", err)
	}
	return sessionToDomain(row), nil
}

func (r *sessionRepository) MarkReplaced(ctx context.Context, id, replacedBy uuid.UUID) (Session, error) {
	row, err := r.queries(ctx).MarkSessionReplaced(ctx, sqlc.MarkSessionReplacedParams{
		ID:         id,
		ReplacedBy: toPgUUID(replacedBy),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Session{}, ErrSessionNotFound
		}
		return Session{}, fmt.Errorf("auth: failed to mark session replaced: %w", err)
	}
	return sessionToDomain(row), nil
}

func (r *sessionRepository) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	if _, err := r.queries(ctx).RevokeAllUserSessions(ctx, userID); err != nil {
		return fmt.Errorf("auth: failed to revoke user sessions: %w", err)
	}
	return nil
}

type resetTokenRepository struct {
	pool *pgxpool.Pool
}

// NewResetTokenRepository creates a ResetTokenRepository backed by the pool.
func NewResetTokenRepository(pool *pgxpool.Pool) ResetTokenRepository {
	return &resetTokenRepository{pool: pool}
}

func (r *resetTokenRepository) queries(ctx context.Context) *sqlc.Queries {
	return sqlc.New(database.Executor(ctx, r.pool))
}

func (r *resetTokenRepository) Create(ctx context.Context, t PasswordResetToken) (PasswordResetToken, error) {
	row, err := r.queries(ctx).CreatePasswordResetToken(ctx, sqlc.CreatePasswordResetTokenParams{
		ID:        t.ID,
		UserID:    t.UserID,
		TokenHash: t.TokenHash,
		ExpiresAt: toTimestamptz(t.ExpiresAt),
	})
	if err != nil {
		return PasswordResetToken{}, fmt.Errorf("auth: failed to create reset token: %w", err)
	}
	return resetTokenToDomain(row), nil
}

func (r *resetTokenRepository) GetByTokenHash(ctx context.Context, hash string) (PasswordResetToken, error) {
	row, err := r.queries(ctx).GetPasswordResetTokenByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PasswordResetToken{}, ErrResetTokenNotFound
		}
		return PasswordResetToken{}, fmt.Errorf("auth: failed to get reset token: %w", err)
	}
	return resetTokenToDomain(row), nil
}

func (r *resetTokenRepository) MarkUsed(ctx context.Context, id uuid.UUID) (PasswordResetToken, error) {
	row, err := r.queries(ctx).MarkPasswordResetTokenUsed(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PasswordResetToken{}, ErrResetTokenNotFound
		}
		return PasswordResetToken{}, fmt.Errorf("auth: failed to mark reset token used: %w", err)
	}
	return resetTokenToDomain(row), nil
}

func sessionToDomain(s sqlc.Session) Session {
	return Session{
		ID:               s.ID,
		UserID:           s.UserID,
		RefreshTokenHash: s.RefreshTokenHash,
		UserAgent:        s.UserAgent,
		IPAddress:        s.IpAddress,
		ExpiresAt:        s.ExpiresAt.Time,
		RevokedAt:        timestamptzPtr(s.RevokedAt),
		ReplacedBy:       uuidPtr(s.ReplacedBy),
		CreatedAt:        s.CreatedAt.Time,
		UpdatedAt:        s.UpdatedAt.Time,
	}
}

func resetTokenToDomain(t sqlc.PasswordResetToken) PasswordResetToken {
	return PasswordResetToken{
		ID:        t.ID,
		UserID:    t.UserID,
		TokenHash: t.TokenHash,
		ExpiresAt: t.ExpiresAt.Time,
		UsedAt:    timestamptzPtr(t.UsedAt),
		CreatedAt: t.CreatedAt.Time,
	}
}

func toTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func toPgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

func timestamptzPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func uuidPtr(id pgtype.UUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}
	v := uuid.UUID(id.Bytes)
	return &v
}
