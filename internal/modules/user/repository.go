package user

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

// uniqueViolationCode is the PostgreSQL error code for a unique constraint
// violation (23505), used to translate low-level DB errors into
// ErrEmailAlreadyExists without leaking driver details to callers.
const uniqueViolationCode = "23505"

// ErrNotFound is returned when no active user matches the given lookup.
var ErrNotFound = errors.New("user: not found")

// ErrEmailAlreadyExists is returned when a create/update would violate the
// unique active-email constraint.
var ErrEmailAlreadyExists = errors.New("user: email already exists")

// AllowedSortColumns lists the columns list endpoints may sort by.
var AllowedSortColumns = []string{"created_at", "email"}

// DefaultSortColumn is used when no valid sort column is requested.
const DefaultSortColumn = "created_at"

// UpdateParams carries the partial fields to update on a user. Nil fields
// are left unchanged.
type UpdateParams struct {
	Email        *string
	PasswordHash *string
}

// Repository defines the persistence operations for users, implemented on
// top of SQLC-generated queries. It never receives a database.DBTX
// directly — see Executor(ctx) — so it transparently participates in an
// ambient transaction started via database.TxManager.
type Repository interface {
	Create(ctx context.Context, u User) (User, error)
	GetByID(ctx context.Context, id uuid.UUID) (User, error)
	GetByEmail(ctx context.Context, email string) (User, error)
	Update(ctx context.Context, id uuid.UUID, params UpdateParams) (User, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, req pagination.Request) ([]User, int64, error)
}

type repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a new user Repository backed by the given
// connection pool.
func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

// queries returns a SQLC Queries instance bound to the active transaction
// in ctx if present, otherwise to the connection pool.
func (r *repository) queries(ctx context.Context) *sqlc.Queries {
	return sqlc.New(database.Executor(ctx, r.pool))
}

func (r *repository) Create(ctx context.Context, u User) (User, error) {
	row, err := r.queries(ctx).CreateUser(ctx, sqlc.CreateUserParams{
		ID:           u.ID,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return User{}, ErrEmailAlreadyExists
		}
		return User{}, fmt.Errorf("user: failed to create user: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (User, error) {
	row, err := r.queries(ctx).GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, fmt.Errorf("user: failed to get user by id: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) GetByEmail(ctx context.Context, email string) (User, error) {
	row, err := r.queries(ctx).GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, fmt.Errorf("user: failed to get user by email: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) Update(ctx context.Context, id uuid.UUID, params UpdateParams) (User, error) {
	row, err := r.queries(ctx).UpdateUser(ctx, sqlc.UpdateUserParams{
		ID:           id,
		Email:        params.Email,
		PasswordHash: params.PasswordHash,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrNotFound
		}
		if isUniqueViolation(err) {
			return User{}, ErrEmailAlreadyExists
		}
		return User{}, fmt.Errorf("user: failed to update user: %w", err)
	}
	return toDomain(row), nil
}

func (r *repository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	rows, err := r.queries(ctx).SoftDeleteUser(ctx, id)
	if err != nil {
		return fmt.Errorf("user: failed to delete user: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *repository) List(ctx context.Context, req pagination.Request) ([]User, int64, error) {
	q := r.queries(ctx)

	var search *string
	if req.Search != "" {
		search = &req.Search
	}

	total, err := q.CountUsers(ctx, search)
	if err != nil {
		return nil, 0, fmt.Errorf("user: failed to count users: %w", err)
	}

	limit := int32(req.Limit)
	offset := int32(req.Offset())

	var rows []sqlc.User
	switch req.SortBy {
	case "email":
		rows, err = q.ListUsersByEmail(ctx, sqlc.ListUsersByEmailParams{
			Search: search, SortDir: req.SortDir, LimitCount: limit, OffsetCount: offset,
		})
	default:
		rows, err = q.ListUsersByCreatedAt(ctx, sqlc.ListUsersByCreatedAtParams{
			Search: search, SortDir: req.SortDir, LimitCount: limit, OffsetCount: offset,
		})
	}
	if err != nil {
		return nil, 0, fmt.Errorf("user: failed to list users: %w", err)
	}

	users := make([]User, 0, len(rows))
	for _, row := range rows {
		users = append(users, toDomain(row))
	}

	return users, total, nil
}

func toDomain(u sqlc.User) User {
	return User{
		BaseModel: utils.BaseModel{
			ID:        u.ID,
			CreatedAt: u.CreatedAt.Time,
			UpdatedAt: u.UpdatedAt.Time,
			DeletedAt: &u.DeletedAt.Time,
		},
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
	}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode
}
