// Package userrole manages assignments between users and roles, and permission checks.
package userrole

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yourorg/my-golang/internal/platform/database"
	"github.com/yourorg/my-golang/internal/platform/database/sqlc"
)

const uniqueViolationCode = "23505"

// ErrAssignmentExists is returned when a user/role assignment already exists.
var ErrAssignmentExists = errors.New("user_role: assignment already exists")

// ErrAssignmentNotFound is returned when an assignment does not exist.
var ErrAssignmentNotFound = errors.New("user_role: assignment not found")

// Repository defines persistence operations for user-role assignments.
type Repository interface {
	Assign(ctx context.Context, userID, roleID uuid.UUID) error
	Revoke(ctx context.Context, userID, roleID uuid.UUID) error
	UserHasPermission(ctx context.Context, userID uuid.UUID, key string) (bool, error)
}

type repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a user-role Repository backed by the given pool.
func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

func (r *repository) queries(ctx context.Context) *sqlc.Queries {
	return sqlc.New(database.Executor(ctx, r.pool))
}

func (r *repository) Assign(ctx context.Context, userID, roleID uuid.UUID) error {
	_, err := r.queries(ctx).AssignUserRole(ctx, sqlc.AssignUserRoleParams{
		UserID: userID,
		RoleID: roleID,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return ErrAssignmentExists
		}
		return fmt.Errorf("user_role: failed to assign: %w", err)
	}
	return nil
}

func (r *repository) Revoke(ctx context.Context, userID, roleID uuid.UUID) error {
	rows, err := r.queries(ctx).RevokeUserRole(ctx, sqlc.RevokeUserRoleParams{
		UserID: userID,
		RoleID: roleID,
	})
	if err != nil {
		return fmt.Errorf("user_role: failed to revoke: %w", err)
	}
	if rows == 0 {
		return ErrAssignmentNotFound
	}
	return nil
}

func (r *repository) UserHasPermission(ctx context.Context, userID uuid.UUID, key string) (bool, error) {
	has, err := r.queries(ctx).UserHasPermission(ctx, sqlc.UserHasPermissionParams{
		UserID: userID,
		Key:    key,
	})
	if err != nil {
		return false, fmt.Errorf("user_role: failed to check permission: %w", err)
	}
	return has, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode
}
