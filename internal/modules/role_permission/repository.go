// Package rolepermission manages assignments between roles and permissions.
package rolepermission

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

// ErrAssignmentExists is returned when a role/permission assignment already exists.
var ErrAssignmentExists = errors.New("role_permission: assignment already exists")

// ErrAssignmentNotFound is returned when an assignment does not exist.
var ErrAssignmentNotFound = errors.New("role_permission: assignment not found")

// Repository defines persistence operations for role-permission assignments.
type Repository interface {
	Assign(ctx context.Context, roleID, permissionID uuid.UUID) error
	Revoke(ctx context.Context, roleID, permissionID uuid.UUID) error
}

type repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a role-permission Repository backed by the given pool.
func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

func (r *repository) queries(ctx context.Context) *sqlc.Queries {
	return sqlc.New(database.Executor(ctx, r.pool))
}

func (r *repository) Assign(ctx context.Context, roleID, permissionID uuid.UUID) error {
	_, err := r.queries(ctx).AssignRolePermission(ctx, sqlc.AssignRolePermissionParams{
		RoleID:       roleID,
		PermissionID: permissionID,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return ErrAssignmentExists
		}
		return fmt.Errorf("role_permission: failed to assign: %w", err)
	}
	return nil
}

func (r *repository) Revoke(ctx context.Context, roleID, permissionID uuid.UUID) error {
	rows, err := r.queries(ctx).RevokeRolePermission(ctx, sqlc.RevokeRolePermissionParams{
		RoleID:       roleID,
		PermissionID: permissionID,
	})
	if err != nil {
		return fmt.Errorf("role_permission: failed to revoke: %w", err)
	}
	if rows == 0 {
		return ErrAssignmentNotFound
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode
}
