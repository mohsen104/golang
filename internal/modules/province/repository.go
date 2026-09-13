package province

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

// ErrNotFound is returned when no active province matches the lookup.
var ErrNotFound = errors.New("province: not found")

// ErrTitleExists is returned when a province title conflicts.
var ErrTitleExists = errors.New("province: title already exists")

// ErrCodeExists is returned when a province code conflicts.
var ErrCodeExists = errors.New("province: code already exists")

// AllowedSortColumns lists columns province list endpoints may sort by.
var AllowedSortColumns = []string{"created_at", "title", "code"}

// DefaultSortColumn is used when no valid sort column is requested.
const DefaultSortColumn = "created_at"

// UpdateParams carries partial fields to update on a province.
type UpdateParams struct {
	Title *string
	Code  *string
}

// Repository defines persistence operations for provinces.
type Repository interface {
	Create(ctx context.Context, p Province) (Province, error)
	GetByID(ctx context.Context, id uuid.UUID) (Province, error)
	GetByTitle(ctx context.Context, title string) (Province, error)
	GetByCode(ctx context.Context, code string) (Province, error)
	Update(ctx context.Context, id uuid.UUID, params UpdateParams) (Province, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, req pagination.Request) ([]Province, int64, error)
}

type repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a province Repository backed by the given pool.
func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

func (r *repository) queries(ctx context.Context) *sqlc.Queries {
	return sqlc.New(database.Executor(ctx, r.pool))
}

func (r *repository) Create(ctx context.Context, p Province) (Province, error) {
	row, err := r.queries(ctx).CreateProvince(ctx, sqlc.CreateProvinceParams{
		ID:    p.ID,
		Title: p.Title,
		Code:  p.Code,
	})
	if err != nil {
		if conflict := uniqueConflict(err); conflict != nil {
			return Province{}, conflict
		}
		return Province{}, fmt.Errorf("province: failed to create: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (Province, error) {
	row, err := r.queries(ctx).GetProvinceByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Province{}, ErrNotFound
		}
		return Province{}, fmt.Errorf("province: failed to get: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) GetByTitle(ctx context.Context, title string) (Province, error) {
	row, err := r.queries(ctx).GetProvinceByTitle(ctx, title)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Province{}, ErrNotFound
		}
		return Province{}, fmt.Errorf("province: failed to get by title: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) GetByCode(ctx context.Context, code string) (Province, error) {
	row, err := r.queries(ctx).GetProvinceByCode(ctx, code)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Province{}, ErrNotFound
		}
		return Province{}, fmt.Errorf("province: failed to get by code: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) Update(ctx context.Context, id uuid.UUID, params UpdateParams) (Province, error) {
	row, err := r.queries(ctx).UpdateProvince(ctx, sqlc.UpdateProvinceParams{
		ID:    id,
		Title: params.Title,
		Code:  params.Code,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Province{}, ErrNotFound
		}
		if conflict := uniqueConflict(err); conflict != nil {
			return Province{}, conflict
		}
		return Province{}, fmt.Errorf("province: failed to update: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	rows, err := r.queries(ctx).SoftDeleteProvince(ctx, id)
	if err != nil {
		return fmt.Errorf("province: failed to delete: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *repository) List(ctx context.Context, req pagination.Request) ([]Province, int64, error) {
	q := r.queries(ctx)

	var search *string
	if req.Search != "" {
		search = &req.Search
	}

	total, err := q.CountProvinces(ctx, search)
	if err != nil {
		return nil, 0, fmt.Errorf("province: failed to count: %w", err)
	}

	limit := int32(req.Limit)
	offset := int32(req.Offset())

	var rows []sqlc.Province
	switch req.SortBy {
	case "title":
		rows, err = q.ListProvincesByTitle(ctx, sqlc.ListProvincesByTitleParams{
			Search: search, SortDir: req.SortDir, LimitCount: limit, OffsetCount: offset,
		})
	case "code":
		rows, err = q.ListProvincesByCode(ctx, sqlc.ListProvincesByCodeParams{
			Search: search, SortDir: req.SortDir, LimitCount: limit, OffsetCount: offset,
		})
	default:
		rows, err = q.ListProvincesByCreatedAt(ctx, sqlc.ListProvincesByCreatedAtParams{
			Search: search, SortDir: req.SortDir, LimitCount: limit, OffsetCount: offset,
		})
	}
	if err != nil {
		return nil, 0, fmt.Errorf("province: failed to list: %w", err)
	}

	provinces := make([]Province, 0, len(rows))
	for _, row := range rows {
		provinces = append(provinces, toDomain(row))
	}
	return provinces, total, nil
}

func toDomain(p sqlc.Province) Province {
	return Province{
		BaseModel: utils.BaseModel{
			ID:        p.ID,
			CreatedAt: p.CreatedAt.Time,
			UpdatedAt: p.UpdatedAt.Time,
		},
		Title: p.Title,
		Code:  p.Code,
	}
}

func uniqueConflict(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != uniqueViolationCode {
		return nil
	}
	switch pgErr.ConstraintName {
	case "idx_provinces_code":
		return ErrCodeExists
	default:
		return ErrTitleExists
	}
}
