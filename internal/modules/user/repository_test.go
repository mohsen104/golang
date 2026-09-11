package user_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yourorg/my-golang/internal/modules/user"
	"github.com/yourorg/my-golang/internal/platform/security"
	"github.com/yourorg/my-golang/internal/platform/utils"
	"github.com/yourorg/my-golang/pkg/pagination"
)

// newTestPool connects to a real PostgreSQL instance for repository
// integration tests. It requires the `users` table to already exist
// (via `make migrate-up`) and skips the test entirely if TEST_DATABASE_URL
// is not set or the database is unreachable, so these tests never fail
// developer machines or CI jobs that don't provision a database.
func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping repository integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Skipf("failed to connect to test database: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Skipf("test database not reachable: %v", err)
	}

	t.Cleanup(pool.Close)

	return pool
}

func TestUserRepository_CreateAndGet(t *testing.T) {
	t.Parallel()

	pool := newTestPool(t)
	repo := user.NewRepository(pool)
	ctx := context.Background()

	id, err := utils.NewUUIDv7()
	require.NoError(t, err)

	hash, err := security.HashPassword("Str0ngP@ssword!")
	require.NoError(t, err)

	email := "repo-test-" + id.String() + "@example.com"

	created, err := repo.Create(ctx, user.User{
		BaseModel:    utils.BaseModel{ID: id},
		Email:        email,
		PasswordHash: hash,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = repo.SoftDelete(context.Background(), created.ID) })

	assert.Equal(t, email, created.Email)

	fetched, err := repo.GetByID(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, email, fetched.Email)

	byEmail, err := repo.GetByEmail(ctx, email)
	require.NoError(t, err)
	assert.Equal(t, created.ID, byEmail.ID)
}

func TestUserRepository_DuplicateEmail(t *testing.T) {
	t.Parallel()

	pool := newTestPool(t)
	repo := user.NewRepository(pool)
	ctx := context.Background()

	id1, err := utils.NewUUIDv7()
	require.NoError(t, err)
	hash, err := security.HashPassword("Str0ngP@ssword!")
	require.NoError(t, err)

	email := "dup-test-" + id1.String() + "@example.com"

	_, err = repo.Create(ctx, user.User{BaseModel: utils.BaseModel{ID: id1}, Email: email, PasswordHash: hash})
	require.NoError(t, err)
	t.Cleanup(func() { _ = repo.SoftDelete(context.Background(), id1) })

	id2, err := utils.NewUUIDv7()
	require.NoError(t, err)

	_, err = repo.Create(ctx, user.User{BaseModel: utils.BaseModel{ID: id2}, Email: email, PasswordHash: hash})
	assert.ErrorIs(t, err, user.ErrEmailAlreadyExists)
}

func TestUserRepository_SoftDelete_NotFound(t *testing.T) {
	t.Parallel()

	pool := newTestPool(t)
	repo := user.NewRepository(pool)

	id, err := utils.NewUUIDv7()
	require.NoError(t, err)

	err = repo.SoftDelete(context.Background(), id)
	assert.ErrorIs(t, err, user.ErrNotFound)
}

func TestUserRepository_List(t *testing.T) {
	t.Parallel()

	pool := newTestPool(t)
	repo := user.NewRepository(pool)
	ctx := context.Background()

	id, err := utils.NewUUIDv7()
	require.NoError(t, err)
	hash, err := security.HashPassword("Str0ngP@ssword!")
	require.NoError(t, err)

	email := "list-test-" + id.String() + "@example.com"
	_, err = repo.Create(ctx, user.User{BaseModel: utils.BaseModel{ID: id}, Email: email, PasswordHash: hash})
	require.NoError(t, err)
	t.Cleanup(func() { _ = repo.SoftDelete(context.Background(), id) })

	req := pagination.Request{Page: 1, Limit: 10, Search: email}
	req.Normalize()

	users, total, err := repo.List(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, users, 1)
	assert.Equal(t, email, users[0].Email)
}
