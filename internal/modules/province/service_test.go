package province_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"github.com/yourorg/my-golang/internal/modules/audit"
	"github.com/yourorg/my-golang/internal/modules/province"
	"github.com/yourorg/my-golang/internal/platform/utils"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/pagination"
)

type fakeProvinceRepo struct {
	provinces map[uuid.UUID]province.Province
	getCalls  int
}

func newFakeProvinceRepo() *fakeProvinceRepo {
	return &fakeProvinceRepo{provinces: make(map[uuid.UUID]province.Province)}
}

func (r *fakeProvinceRepo) Create(_ context.Context, p province.Province) (province.Province, error) {
	for _, existing := range r.provinces {
		if existing.IsDeleted() {
			continue
		}
		if existing.Title == p.Title {
			return province.Province{}, province.ErrTitleExists
		}
		if existing.Code == p.Code {
			return province.Province{}, province.ErrCodeExists
		}
	}
	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	r.provinces[p.ID] = p
	return p, nil
}

func (r *fakeProvinceRepo) GetByID(_ context.Context, id uuid.UUID) (province.Province, error) {
	r.getCalls++
	p, ok := r.provinces[id]
	if !ok || p.IsDeleted() {
		return province.Province{}, province.ErrNotFound
	}
	return p, nil
}

func (r *fakeProvinceRepo) GetByTitle(_ context.Context, title string) (province.Province, error) {
	for _, p := range r.provinces {
		if p.Title == title && !p.IsDeleted() {
			return p, nil
		}
	}
	return province.Province{}, province.ErrNotFound
}

func (r *fakeProvinceRepo) GetByCode(_ context.Context, code string) (province.Province, error) {
	for _, p := range r.provinces {
		if p.Code == code && !p.IsDeleted() {
			return p, nil
		}
	}
	return province.Province{}, province.ErrNotFound
}

func (r *fakeProvinceRepo) Update(_ context.Context, id uuid.UUID, params province.UpdateParams) (province.Province, error) {
	p, ok := r.provinces[id]
	if !ok || p.IsDeleted() {
		return province.Province{}, province.ErrNotFound
	}
	if params.Title != nil {
		p.Title = *params.Title
	}
	if params.Code != nil {
		p.Code = *params.Code
	}
	p.UpdatedAt = time.Now().UTC()
	r.provinces[id] = p
	return p, nil
}

func (r *fakeProvinceRepo) SoftDelete(_ context.Context, id uuid.UUID) error {
	p, ok := r.provinces[id]
	if !ok || p.IsDeleted() {
		return province.ErrNotFound
	}
	now := time.Now().UTC()
	p.DeletedAt = &now
	r.provinces[id] = p
	return nil
}

func (r *fakeProvinceRepo) List(_ context.Context, _ pagination.Request) ([]province.Province, int64, error) {
	out := make([]province.Province, 0)
	for _, p := range r.provinces {
		if !p.IsDeleted() {
			out = append(out, p)
		}
	}
	return out, int64(len(out)), nil
}

type nopTxManager struct{}

func (nopTxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

type nopAuditor struct{}

func (nopAuditor) Record(context.Context, audit.Entry) error { return nil }

type memoryCache struct {
	mu      sync.Mutex
	data    map[string]string
	failGet bool
	failSet bool
	failDel bool
	setKeys []string
	delKeys []string
}

func newMemoryCache() *memoryCache {
	return &memoryCache{data: make(map[string]string)}
}

func (c *memoryCache) Get(_ context.Context, key string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.failGet {
		return "", errors.New("redis unavailable")
	}
	v, ok := c.data[key]
	if !ok {
		return "", redis.Nil
	}
	return v, nil
}

func (c *memoryCache) Set(_ context.Context, key, value string, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.setKeys = append(c.setKeys, key)
	if c.failSet {
		return errors.New("redis unavailable")
	}
	c.data[key] = value
	return nil
}

func (c *memoryCache) Del(_ context.Context, keys ...string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.delKeys = append(c.delKeys, keys...)
	if c.failDel {
		return errors.New("redis unavailable")
	}
	for _, key := range keys {
		delete(c.data, key)
	}
	return nil
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func newTestService(repo *fakeProvinceRepo, cache province.CacheStore) province.Service {
	return province.NewService(repo, nopTxManager{}, nopAuditor{}, cache, discardLogger())
}

func TestCreateProvinceConflict(t *testing.T) {
	svc := newTestService(newFakeProvinceRepo(), nil)
	ctx := context.Background()

	created, err := svc.Create(ctx, province.CreateProvinceRequest{Title: "Tehran", Code: "07"})
	require.NoError(t, err)
	require.Equal(t, "Tehran", created.Title)
	require.Equal(t, "07", created.Code)

	_, err = svc.Create(ctx, province.CreateProvinceRequest{Title: "Tehran", Code: "99"})
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, apperrors.As(err, &appErr))
	require.Equal(t, apperrors.TypeConflict, appErr.Type)
}

func TestCreateProvinceCodeConflict(t *testing.T) {
	svc := newTestService(newFakeProvinceRepo(), nil)
	ctx := context.Background()

	_, err := svc.Create(ctx, province.CreateProvinceRequest{Title: "Tehran", Code: "07"})
	require.NoError(t, err)

	_, err = svc.Create(ctx, province.CreateProvinceRequest{Title: "Alborz", Code: "07"})
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, apperrors.As(err, &appErr))
	require.Equal(t, apperrors.TypeConflict, appErr.Type)
}

func TestGetProvinceNotFound(t *testing.T) {
	svc := newTestService(newFakeProvinceRepo(), newMemoryCache())
	ctx := context.Background()

	_, err := svc.Get(ctx, uuid.New().String())
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, apperrors.As(err, &appErr))
	require.Equal(t, apperrors.TypeNotFound, appErr.Type)
}

func TestGetProvinceCacheMissThenHit(t *testing.T) {
	repo := newFakeProvinceRepo()
	cache := newMemoryCache()
	svc := newTestService(repo, cache)
	ctx := context.Background()

	created, err := svc.Create(ctx, province.CreateProvinceRequest{Title: "Tehran", Code: "07"})
	require.NoError(t, err)
	require.NotEmpty(t, cache.setKeys)

	id, err := uuid.Parse(created.ID)
	require.NoError(t, err)
	delete(cache.data, "province:"+id.String())
	repo.getCalls = 0

	got, err := svc.Get(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, "Tehran", got.Title)
	require.Equal(t, 1, repo.getCalls)

	got, err = svc.Get(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, "Tehran", got.Title)
	require.Equal(t, 1, repo.getCalls, "second get should be served from cache")
}

func TestGetProvinceFallsBackWhenRedisDown(t *testing.T) {
	repo := newFakeProvinceRepo()
	cache := newMemoryCache()
	cache.failGet = true
	svc := newTestService(repo, cache)
	ctx := context.Background()

	created, err := svc.Create(ctx, province.CreateProvinceRequest{Title: "Tehran", Code: "07"})
	require.NoError(t, err)
	repo.getCalls = 0

	got, err := svc.Get(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, "Tehran", got.Title)
	require.Equal(t, 1, repo.getCalls)
}

func TestUpdateWriteThroughAndCacheSetFailureDoesNotFailWrite(t *testing.T) {
	repo := newFakeProvinceRepo()
	cache := newMemoryCache()
	svc := newTestService(repo, cache)
	ctx := context.Background()

	created, err := svc.Create(ctx, province.CreateProvinceRequest{Title: "Tehran", Code: "07"})
	require.NoError(t, err)

	id, err := uuid.Parse(created.ID)
	require.NoError(t, err)
	key := "province:" + id.String()
	require.Contains(t, cache.data, key)

	cache.failSet = true
	title := "Tehran Province"
	updated, err := svc.Update(ctx, created.ID, province.UpdateProvinceRequest{Title: &title})
	require.NoError(t, err)
	require.Equal(t, title, updated.Title)
	require.Equal(t, title, repo.provinces[id].Title)
	_, err = cache.Get(ctx, key)
	require.ErrorIs(t, err, redis.Nil, "stale entry should be deleted even if SET fails")

	repo.getCalls = 0
	got, err := svc.Get(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, title, got.Title)
	require.Equal(t, 1, repo.getCalls)
}

func TestDeleteInvalidatesCache(t *testing.T) {
	repo := newFakeProvinceRepo()
	cache := newMemoryCache()
	svc := newTestService(repo, cache)
	ctx := context.Background()

	created, err := svc.Create(ctx, province.CreateProvinceRequest{Title: "Tehran", Code: "07"})
	require.NoError(t, err)

	id, err := uuid.Parse(created.ID)
	require.NoError(t, err)
	key := "province:" + id.String()
	require.Contains(t, cache.data, key)

	err = svc.Delete(ctx, created.ID)
	require.NoError(t, err)
	_, err = cache.Get(ctx, key)
	require.ErrorIs(t, err, redis.Nil)

	_, err = svc.Get(ctx, created.ID)
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, apperrors.As(err, &appErr))
	require.Equal(t, apperrors.TypeNotFound, appErr.Type)
}

func TestDeleteSucceedsWhenCacheDelFails(t *testing.T) {
	repo := newFakeProvinceRepo()
	cache := newMemoryCache()
	svc := newTestService(repo, cache)
	ctx := context.Background()

	created, err := svc.Create(ctx, province.CreateProvinceRequest{Title: "Tehran", Code: "07"})
	require.NoError(t, err)

	cache.failDel = true
	err = svc.Delete(ctx, created.ID)
	require.NoError(t, err)

	id, err := uuid.Parse(created.ID)
	require.NoError(t, err)
	require.True(t, repo.provinces[id].IsDeleted())
}

func TestGetIgnoresCorruptCacheEntry(t *testing.T) {
	repo := newFakeProvinceRepo()
	cache := newMemoryCache()
	svc := newTestService(repo, cache)
	ctx := context.Background()

	id := uuid.MustParse("018f0000-0000-7000-8000-000000000001")
	now := time.Now().UTC()
	repo.provinces[id] = province.Province{
		BaseModel: utils.BaseModel{ID: id, CreatedAt: now, UpdatedAt: now},
		Title:     "Tehran",
		Code:      "07",
	}
	cache.data["province:"+id.String()] = "{not-json"

	got, err := svc.Get(ctx, id.String())
	require.NoError(t, err)
	require.Equal(t, "Tehran", got.Title)
	require.Equal(t, 1, repo.getCalls)

	// Corrupt key should have been invalidated and then re-warmed.
	raw, ok := cache.data["province:"+id.String()]
	require.True(t, ok)
	var cached province.Province
	require.NoError(t, json.Unmarshal([]byte(raw), &cached))
	require.Equal(t, "Tehran", cached.Title)
}
