package rbac

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yourorg/my-golang/internal/platform/database"
	"github.com/yourorg/my-golang/internal/platform/database/sqlc"
	"github.com/yourorg/my-golang/internal/platform/utils"
	"github.com/yourorg/my-golang/pkg/pagination"
)

const uniqueViolationCode = "23505"

// ErrRoleNotFound is returned when no active role matches the lookup.
var ErrRoleNotFound = errors.New("rbac: role not found")

// ErrPermissionNotFound is returned when no active permission matches the lookup.
var ErrPermissionNotFound = errors.New("rbac: permission not found")

// ErrRoleNameExists is returned when a role name conflicts.
var ErrRoleNameExists = errors.New("rbac: role name already exists")

// ErrPermissionKeyExists is returned when a permission key conflicts.
var ErrPermissionKeyExists = errors.New("rbac: permission key already exists")

// ErrAssignmentExists is returned when a role/permission assignment already exists.
var ErrAssignmentExists = errors.New("rbac: assignment already exists")

// ErrAssignmentNotFound is returned when an assignment does not exist.
var ErrAssignmentNotFound = errors.New("rbac: assignment not found")

// AllowedRoleSortColumns lists columns role list endpoints may sort by.
var AllowedRoleSortColumns = []string{"created_at", "name"}

// AllowedPermissionSortColumns lists columns permission list endpoints may sort by.
var AllowedPermissionSortColumns = []string{"created_at", "key"}

// DefaultSortColumn is used when no valid sort column is requested.
const DefaultSortColumn = "created_at"

// RoleUpdateParams carries partial fields to update on a role.
type RoleUpdateParams struct {
	Name        *string
	Description *string
}

// PermissionUpdateParams carries partial fields to update on a permission.
type PermissionUpdateParams struct {
	Key         *string
	Description *string
}

// Repository defines persistence operations for RBAC entities.
type Repository interface {
	CreateRole(ctx context.Context, r Role) (Role, error)
	GetRoleByID(ctx context.Context, id uuid.UUID) (Role, error)
	GetRoleByName(ctx context.Context, name string) (Role, error)
	UpdateRole(ctx context.Context, id uuid.UUID, params RoleUpdateParams) (Role, error)
	SoftDeleteRole(ctx context.Context, id uuid.UUID) error
	ListRoles(ctx context.Context, req pagination.Request) ([]Role, int64, error)

	CreatePermission(ctx context.Context, p Permission) (Permission, error)
	GetPermissionByID(ctx context.Context, id uuid.UUID) (Permission, error)
	GetPermissionByKey(ctx context.Context, key string) (Permission, error)
	UpdatePermission(ctx context.Context, id uuid.UUID, params PermissionUpdateParams) (Permission, error)
	SoftDeletePermission(ctx context.Context, id uuid.UUID) error
	ListPermissions(ctx context.Context, req pagination.Request) ([]Permission, int64, error)

	AssignUserRole(ctx context.Context, userID, roleID uuid.UUID) error
	RevokeUserRole(ctx context.Context, userID, roleID uuid.UUID) error
	AssignRolePermission(ctx context.Context, roleID, permissionID uuid.UUID) error
	RevokeRolePermission(ctx context.Context, roleID, permissionID uuid.UUID) error
	UserHasPermission(ctx context.Context, userID uuid.UUID, key string) (bool, error)
}

type repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates an RBAC Repository backed by the given pool.
func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

func (r *repository) queries(ctx context.Context) *sqlc.Queries {
	return sqlc.New(database.Executor(ctx, r.pool))
}

func (r *repository) CreateRole(ctx context.Context, role Role) (Role, error) {
	row, err := r.queries(ctx).CreateRole(ctx, sqlc.CreateRoleParams{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return Role{}, ErrRoleNameExists
		}
		return Role{}, fmt.Errorf("rbac: failed to create role: %w", err)
	}
	return roleToDomain(row), nil
}

func (r *repository) GetRoleByID(ctx context.Context, id uuid.UUID) (Role, error) {
	row, err := r.queries(ctx).GetRoleByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Role{}, ErrRoleNotFound
		}
		return Role{}, fmt.Errorf("rbac: failed to get role: %w", err)
	}
	return roleToDomain(row), nil
}

func (r *repository) GetRoleByName(ctx context.Context, name string) (Role, error) {
	row, err := r.queries(ctx).GetRoleByName(ctx, name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Role{}, ErrRoleNotFound
		}
		return Role{}, fmt.Errorf("rbac: failed to get role by name: %w", err)
	}
	return roleToDomain(row), nil
}

func (r *repository) UpdateRole(ctx context.Context, id uuid.UUID, params RoleUpdateParams) (Role, error) {
	row, err := r.queries(ctx).UpdateRole(ctx, sqlc.UpdateRoleParams{
		ID:          id,
		Name:        params.Name,
		Description: params.Description,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Role{}, ErrRoleNotFound
		}
		if isUniqueViolation(err) {
			return Role{}, ErrRoleNameExists
		}
		return Role{}, fmt.Errorf("rbac: failed to update role: %w", err)
	}
	return roleToDomain(row), nil
}

func (r *repository) SoftDeleteRole(ctx context.Context, id uuid.UUID) error {
	rows, err := r.queries(ctx).SoftDeleteRole(ctx, id)
	if err != nil {
		return fmt.Errorf("rbac: failed to delete role: %w", err)
	}
	if rows == 0 {
		return ErrRoleNotFound
	}
	return nil
}

func (r *repository) ListRoles(ctx context.Context, req pagination.Request) ([]Role, int64, error) {
	q := r.queries(ctx)

	var search *string
	if req.Search != "" {
		search = &req.Search
	}

	total, err := q.CountRoles(ctx, search)
	if err != nil {
		return nil, 0, fmt.Errorf("rbac: failed to count roles: %w", err)
	}

	limit := int32(req.Limit)
	offset := int32(req.Offset())

	var rows []sqlc.Role
	switch req.SortBy {
	case "name":
		rows, err = q.ListRolesByName(ctx, sqlc.ListRolesByNameParams{
			Search: search, SortDir: req.SortDir, LimitCount: limit, OffsetCount: offset,
		})
	default:
		rows, err = q.ListRolesByCreatedAt(ctx, sqlc.ListRolesByCreatedAtParams{
			Search: search, SortDir: req.SortDir, LimitCount: limit, OffsetCount: offset,
		})
	}
	if err != nil {
		return nil, 0, fmt.Errorf("rbac: failed to list roles: %w", err)
	}

	roles := make([]Role, 0, len(rows))
	for _, row := range rows {
		roles = append(roles, roleToDomain(row))
	}
	return roles, total, nil
}

func (r *repository) CreatePermission(ctx context.Context, p Permission) (Permission, error) {
	row, err := r.queries(ctx).CreatePermission(ctx, sqlc.CreatePermissionParams{
		ID:          p.ID,
		Key:         p.Key,
		Description: p.Description,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return Permission{}, ErrPermissionKeyExists
		}
		return Permission{}, fmt.Errorf("rbac: failed to create permission: %w", err)
	}
	return permissionToDomain(row), nil
}

func (r *repository) GetPermissionByID(ctx context.Context, id uuid.UUID) (Permission, error) {
	row, err := r.queries(ctx).GetPermissionByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Permission{}, ErrPermissionNotFound
		}
		return Permission{}, fmt.Errorf("rbac: failed to get permission: %w", err)
	}
	return permissionToDomain(row), nil
}

func (r *repository) GetPermissionByKey(ctx context.Context, key string) (Permission, error) {
	row, err := r.queries(ctx).GetPermissionByKey(ctx, key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Permission{}, ErrPermissionNotFound
		}
		return Permission{}, fmt.Errorf("rbac: failed to get permission by key: %w", err)
	}
	return permissionToDomain(row), nil
}

func (r *repository) UpdatePermission(ctx context.Context, id uuid.UUID, params PermissionUpdateParams) (Permission, error) {
	row, err := r.queries(ctx).UpdatePermission(ctx, sqlc.UpdatePermissionParams{
		ID:          id,
		Key:         params.Key,
		Description: params.Description,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Permission{}, ErrPermissionNotFound
		}
		if isUniqueViolation(err) {
			return Permission{}, ErrPermissionKeyExists
		}
		return Permission{}, fmt.Errorf("rbac: failed to update permission: %w", err)
	}
	return permissionToDomain(row), nil
}

func (r *repository) SoftDeletePermission(ctx context.Context, id uuid.UUID) error {
	rows, err := r.queries(ctx).SoftDeletePermission(ctx, id)
	if err != nil {
		return fmt.Errorf("rbac: failed to delete permission: %w", err)
	}
	if rows == 0 {
		return ErrPermissionNotFound
	}
	return nil
}

func (r *repository) ListPermissions(ctx context.Context, req pagination.Request) ([]Permission, int64, error) {
	q := r.queries(ctx)

	var search *string
	if req.Search != "" {
		search = &req.Search
	}

	total, err := q.CountPermissions(ctx, search)
	if err != nil {
		return nil, 0, fmt.Errorf("rbac: failed to count permissions: %w", err)
	}

	limit := int32(req.Limit)
	offset := int32(req.Offset())

	var rows []sqlc.Permission
	switch req.SortBy {
	case "key":
		rows, err = q.ListPermissionsByKey(ctx, sqlc.ListPermissionsByKeyParams{
			Search: search, SortDir: req.SortDir, LimitCount: limit, OffsetCount: offset,
		})
	default:
		rows, err = q.ListPermissionsByCreatedAt(ctx, sqlc.ListPermissionsByCreatedAtParams{
			Search: search, SortDir: req.SortDir, LimitCount: limit, OffsetCount: offset,
		})
	}
	if err != nil {
		return nil, 0, fmt.Errorf("rbac: failed to list permissions: %w", err)
	}

	permissions := make([]Permission, 0, len(rows))
	for _, row := range rows {
		permissions = append(permissions, permissionToDomain(row))
	}
	return permissions, total, nil
}

func (r *repository) AssignUserRole(ctx context.Context, userID, roleID uuid.UUID) error {
	_, err := r.queries(ctx).AssignUserRole(ctx, sqlc.AssignUserRoleParams{
		UserID: userID,
		RoleID: roleID,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return ErrAssignmentExists
		}
		return fmt.Errorf("rbac: failed to assign user role: %w", err)
	}
	return nil
}

func (r *repository) RevokeUserRole(ctx context.Context, userID, roleID uuid.UUID) error {
	rows, err := r.queries(ctx).RevokeUserRole(ctx, sqlc.RevokeUserRoleParams{
		UserID: userID,
		RoleID: roleID,
	})
	if err != nil {
		return fmt.Errorf("rbac: failed to revoke user role: %w", err)
	}
	if rows == 0 {
		return ErrAssignmentNotFound
	}
	return nil
}

func (r *repository) AssignRolePermission(ctx context.Context, roleID, permissionID uuid.UUID) error {
	_, err := r.queries(ctx).AssignRolePermission(ctx, sqlc.AssignRolePermissionParams{
		RoleID:       roleID,
		PermissionID: permissionID,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return ErrAssignmentExists
		}
		return fmt.Errorf("rbac: failed to assign role permission: %w", err)
	}
	return nil
}

func (r *repository) RevokeRolePermission(ctx context.Context, roleID, permissionID uuid.UUID) error {
	rows, err := r.queries(ctx).RevokeRolePermission(ctx, sqlc.RevokeRolePermissionParams{
		RoleID:       roleID,
		PermissionID: permissionID,
	})
	if err != nil {
		return fmt.Errorf("rbac: failed to revoke role permission: %w", err)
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
		return false, fmt.Errorf("rbac: failed to check permission: %w", err)
	}
	return has, nil
}

func roleToDomain(r sqlc.Role) Role {
	return Role{
		BaseModel: utils.BaseModel{
			ID:        r.ID,
			CreatedAt: r.CreatedAt.Time,
			UpdatedAt: r.UpdatedAt.Time,
		},
		Name:        r.Name,
		Description: r.Description,
	}
}

func permissionToDomain(p sqlc.Permission) Permission {
	return Permission{
		BaseModel: utils.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt.Time,
			UpdatedAt: p.UpdatedAt.Time,
		},
		Key:         p.Key,
		Description: p.Description,
	}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode
}
