package audit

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
	"github.com/yourorg/my-golang/pkg/pagination"
)

// ErrNotFound is returned when no audit log matches the lookup.
var ErrNotFound = errors.New("audit: not found")

// AllowedSortColumns lists columns audit list endpoints may sort by.
var AllowedSortColumns = []string{"created_at"}

// DefaultSortColumn is used when no valid sort column is requested.
const DefaultSortColumn = "created_at"

// Repository defines persistence operations for audit logs.
type Repository interface {
	Create(ctx context.Context, log Log) (Log, error)
	GetByID(ctx context.Context, id uuid.UUID) (Log, error)
	List(ctx context.Context, req pagination.Request, filters ListFilters) ([]Log, int64, error)
}

type repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates an audit Repository backed by the given pool.
func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

func (r *repository) queries(ctx context.Context) *sqlc.Queries {
	return sqlc.New(database.Executor(ctx, r.pool))
}

func (r *repository) Create(ctx context.Context, log Log) (Log, error) {
	row, err := r.queries(ctx).CreateAuditLog(ctx, sqlc.CreateAuditLogParams{
		ID:         log.ID,
		ActorID:    toPgUUIDPtr(log.ActorID),
		Action:     log.Action,
		Resource:   log.Resource,
		ResourceID: toPgUUIDPtr(log.ResourceID),
		Status:     log.Status,
		IpAddress:  log.IPAddress,
		UserAgent:  log.UserAgent,
		RequestID:  log.RequestID,
		Metadata:   log.Metadata,
	})
	if err != nil {
		return Log{}, fmt.Errorf("audit: failed to create: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (Log, error) {
	row, err := r.queries(ctx).GetAuditLogByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Log{}, ErrNotFound
		}
		return Log{}, fmt.Errorf("audit: failed to get: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) List(ctx context.Context, req pagination.Request, filters ListFilters) ([]Log, int64, error) {
	q := r.queries(ctx)
	params := filterParams(filters)

	total, err := q.CountAuditLogs(ctx, sqlc.CountAuditLogsParams{
		ActorID:     params.ActorID,
		Action:      params.Action,
		Resource:    params.Resource,
		ResourceID:  params.ResourceID,
		Status:      params.Status,
		CreatedFrom: params.CreatedFrom,
		CreatedTo:   params.CreatedTo,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("audit: failed to count: %w", err)
	}

	rows, err := q.ListAuditLogsByCreatedAt(ctx, sqlc.ListAuditLogsByCreatedAtParams{
		ActorID:     params.ActorID,
		Action:      params.Action,
		Resource:    params.Resource,
		ResourceID:  params.ResourceID,
		Status:      params.Status,
		CreatedFrom: params.CreatedFrom,
		CreatedTo:   params.CreatedTo,
		SortDir:     req.SortDir,
		LimitCount:  int32(req.Limit),
		OffsetCount: int32(req.Offset()),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("audit: failed to list: %w", err)
	}

	logs := make([]Log, 0, len(rows))
	for _, row := range rows {
		logs = append(logs, toDomain(row))
	}
	return logs, total, nil
}

type filterParamSet struct {
	ActorID     pgtype.UUID
	Action      *string
	Resource    *string
	ResourceID  pgtype.UUID
	Status      *string
	CreatedFrom pgtype.Timestamptz
	CreatedTo   pgtype.Timestamptz
}

func filterParams(f ListFilters) filterParamSet {
	return filterParamSet{
		ActorID:     toPgUUIDPtr(f.ActorID),
		Action:      f.Action,
		Resource:    f.Resource,
		ResourceID:  toPgUUIDPtr(f.ResourceID),
		Status:      f.Status,
		CreatedFrom: toTimestamptzPtr(f.From),
		CreatedTo:   toTimestamptzPtr(f.To),
	}
}

func toDomain(row sqlc.AuditLog) Log {
	return Log{
		ID:         row.ID,
		ActorID:    fromPgUUID(row.ActorID),
		Action:     row.Action,
		Resource:   row.Resource,
		ResourceID: fromPgUUID(row.ResourceID),
		Status:     row.Status,
		IPAddress:  row.IpAddress,
		UserAgent:  row.UserAgent,
		RequestID:  row.RequestID,
		Metadata:   row.Metadata,
		CreatedAt:  row.CreatedAt.Time,
	}
}

func toPgUUIDPtr(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func fromPgUUID(id pgtype.UUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}
	v := uuid.UUID(id.Bytes)
	return &v
}

func toTimestamptzPtr(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}
