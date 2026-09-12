package permission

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

// ErrNotFound is returned when no active permission matches the lookup.
var ErrNotFound = errors.New("permission: not found")

// ErrKeyExists is returned when a permission key conflicts.
var ErrKeyExists = errors.New("permission: key already exists")

// AllowedSortColumns lists columns permission list endpoints may sort by.
var AllowedSortColumns = []string{"created_at", "key"}

// DefaultSortColumn is used when no valid sort column is requested.
const DefaultSortColumn = "created_at"

// UpdateParams carries partial fields to update on a permission.
type UpdateParams struct {
	Key         *string
	Description *string
}

// Repository defines persistence operations for permissions.
type Repository interface {
	Create(ctx context.Context, p Permission) (Permission, error)
	GetByID(ctx context.Context, id uuid.UUID) (Permission, error)
	GetByKey(ctx context.Context, key string) (Permission, error)
	Update(ctx context.Context, id uuid.UUID, params UpdateParams) (Permission, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, req pagination.Request) ([]Permission, int64, error)
}

type repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a permission Repository backed by the given pool.
func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

func (r *repository) queries(ctx context.Context) *sqlc.Queries {
	return sqlc.New(database.Executor(ctx, r.pool))
}

func (r *repository) Create(ctx context.Context, p Permission) (Permission, error) {
	row, err := r.queries(ctx).CreatePermission(ctx, sqlc.CreatePermissionParams{
		ID:          p.ID,
		Key:         p.Key,
		Description: p.Description,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return Permission{}, ErrKeyExists
		}
		return Permission{}, fmt.Errorf("permission: failed to create: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (Permission, error) {
	row, err := r.queries(ctx).GetPermissionByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Permission{}, ErrNotFound
		}
		return Permission{}, fmt.Errorf("permission: failed to get: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) GetByKey(ctx context.Context, key string) (Permission, error) {
	row, err := r.queries(ctx).GetPermissionByKey(ctx, key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Permission{}, ErrNotFound
		}
		return Permission{}, fmt.Errorf("permission: failed to get by key: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) Update(ctx context.Context, id uuid.UUID, params UpdateParams) (Permission, error) {
	row, err := r.queries(ctx).UpdatePermission(ctx, sqlc.UpdatePermissionParams{
		ID:          id,
		Key:         params.Key,
		Description: params.Description,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Permission{}, ErrNotFound
		}
		if isUniqueViolation(err) {
			return Permission{}, ErrKeyExists
		}
		return Permission{}, fmt.Errorf("permission: failed to update: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	rows, err := r.queries(ctx).SoftDeletePermission(ctx, id)
	if err != nil {
		return fmt.Errorf("permission: failed to delete: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *repository) List(ctx context.Context, req pagination.Request) ([]Permission, int64, error) {
	q := r.queries(ctx)

	var search *string
	if req.Search != "" {
		search = &req.Search
	}

	total, err := q.CountPermissions(ctx, search)
	if err != nil {
		return nil, 0, fmt.Errorf("permission: failed to count: %w", err)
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
		return nil, 0, fmt.Errorf("permission: failed to list: %w", err)
	}

	permissions := make([]Permission, 0, len(rows))
	for _, row := range rows {
		permissions = append(permissions, toDomain(row))
	}
	return permissions, total, nil
}

func toDomain(p sqlc.Permission) Permission {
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
