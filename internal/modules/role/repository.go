package role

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

// ErrNotFound is returned when no active role matches the lookup.
var ErrNotFound = errors.New("role: not found")

// ErrNameExists is returned when a role name conflicts.
var ErrNameExists = errors.New("role: name already exists")

// AllowedSortColumns lists columns role list endpoints may sort by.
var AllowedSortColumns = []string{"created_at", "name"}

// DefaultSortColumn is used when no valid sort column is requested.
const DefaultSortColumn = "created_at"

// UpdateParams carries partial fields to update on a role.
type UpdateParams struct {
	Name        *string
	Description *string
}

// Repository defines persistence operations for roles.
type Repository interface {
	Create(ctx context.Context, r Role) (Role, error)
	GetByID(ctx context.Context, id uuid.UUID) (Role, error)
	GetByName(ctx context.Context, name string) (Role, error)
	Update(ctx context.Context, id uuid.UUID, params UpdateParams) (Role, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, req pagination.Request) ([]Role, int64, error)
}

type repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a role Repository backed by the given pool.
func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

func (r *repository) queries(ctx context.Context) *sqlc.Queries {
	return sqlc.New(database.Executor(ctx, r.pool))
}

func (r *repository) Create(ctx context.Context, role Role) (Role, error) {
	row, err := r.queries(ctx).CreateRole(ctx, sqlc.CreateRoleParams{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return Role{}, ErrNameExists
		}
		return Role{}, fmt.Errorf("role: failed to create: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (Role, error) {
	row, err := r.queries(ctx).GetRoleByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Role{}, ErrNotFound
		}
		return Role{}, fmt.Errorf("role: failed to get: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) GetByName(ctx context.Context, name string) (Role, error) {
	row, err := r.queries(ctx).GetRoleByName(ctx, name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Role{}, ErrNotFound
		}
		return Role{}, fmt.Errorf("role: failed to get by name: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) Update(ctx context.Context, id uuid.UUID, params UpdateParams) (Role, error) {
	row, err := r.queries(ctx).UpdateRole(ctx, sqlc.UpdateRoleParams{
		ID:          id,
		Name:        params.Name,
		Description: params.Description,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Role{}, ErrNotFound
		}
		if isUniqueViolation(err) {
			return Role{}, ErrNameExists
		}
		return Role{}, fmt.Errorf("role: failed to update: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	rows, err := r.queries(ctx).SoftDeleteRole(ctx, id)
	if err != nil {
		return fmt.Errorf("role: failed to delete: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *repository) List(ctx context.Context, req pagination.Request) ([]Role, int64, error) {
	q := r.queries(ctx)

	var search *string
	if req.Search != "" {
		search = &req.Search
	}

	total, err := q.CountRoles(ctx, search)
	if err != nil {
		return nil, 0, fmt.Errorf("role: failed to count: %w", err)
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
		return nil, 0, fmt.Errorf("role: failed to list: %w", err)
	}

	roles := make([]Role, 0, len(rows))
	for _, row := range rows {
		roles = append(roles, toDomain(row))
	}
	return roles, total, nil
}

func toDomain(r sqlc.Role) Role {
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

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode
}
