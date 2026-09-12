package audit_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/yourorg/my-golang/internal/modules/audit"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/pagination"
)

type fakeAuditRepo struct {
	mu   sync.Mutex
	logs map[uuid.UUID]audit.Log
}

func newFakeAuditRepo() *fakeAuditRepo {
	return &fakeAuditRepo{logs: make(map[uuid.UUID]audit.Log)}
}

func (r *fakeAuditRepo) Create(_ context.Context, log audit.Log) (audit.Log, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if log.CreatedAt.IsZero() {
		log.CreatedAt = time.Now().UTC()
	}
	r.logs[log.ID] = log
	return log, nil
}

func (r *fakeAuditRepo) GetByID(_ context.Context, id uuid.UUID) (audit.Log, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	log, ok := r.logs[id]
	if !ok {
		return audit.Log{}, audit.ErrNotFound
	}
	return log, nil
}

func (r *fakeAuditRepo) List(_ context.Context, _ pagination.Request, filters audit.ListFilters) ([]audit.Log, int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]audit.Log, 0, len(r.logs))
	for _, log := range r.logs {
		if filters.Action != nil && log.Action != *filters.Action {
			continue
		}
		if filters.Status != nil && log.Status != *filters.Status {
			continue
		}
		out = append(out, log)
	}
	return out, int64(len(out)), nil
}

func TestSanitizeMetadataStripsSecrets(t *testing.T) {
	raw, err := audit.SanitizeMetadata(map[string]any{
		"email":    "user@example.com",
		"password": "secret",
		"nested": map[string]any{
			"token": "abc",
			"role":  "admin",
		},
	})
	require.NoError(t, err)

	var got map[string]any
	require.NoError(t, json.Unmarshal(raw, &got))
	require.Equal(t, "user@example.com", got["email"])
	_, hasPassword := got["password"]
	require.False(t, hasPassword)

	nested, ok := got["nested"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "admin", nested["role"])
	_, hasToken := nested["token"]
	require.False(t, hasToken)
}

func TestRecordMergesRequestMetaAndSanitizes(t *testing.T) {
	repo := newFakeAuditRepo()
	svc := audit.NewService(repo)

	actor := uuid.MustParse("018f1000-0000-7000-8000-0000000000aa")
	resourceID := uuid.MustParse("018f1000-0000-7000-8000-0000000000bb")

	ctx := audit.WithRequestMeta(context.Background(), audit.RequestMeta{
		ActorID:   &actor,
		IPAddress: "127.0.0.1",
		UserAgent: "test-agent",
		RequestID: "req-1",
	})

	err := svc.Record(ctx, audit.Entry{
		Action:     audit.ActionAuthLogin,
		Resource:   audit.ResourceAuth,
		ResourceID: &resourceID,
		Status:     audit.StatusSuccess,
		Metadata: map[string]any{
			"email":    "user@example.com",
			"password": "should-not-persist",
		},
	})
	require.NoError(t, err)

	require.Len(t, repo.logs, 1)
	var stored audit.Log
	for _, log := range repo.logs {
		stored = log
	}

	require.Equal(t, actor, *stored.ActorID)
	require.Equal(t, resourceID, *stored.ResourceID)
	require.Equal(t, "127.0.0.1", *stored.IPAddress)
	require.Equal(t, "test-agent", *stored.UserAgent)
	require.Equal(t, "req-1", *stored.RequestID)

	var meta map[string]any
	require.NoError(t, json.Unmarshal(stored.Metadata, &meta))
	require.Equal(t, "user@example.com", meta["email"])
	_, hasPassword := meta["password"]
	require.False(t, hasPassword)
}

func TestRecordActorOverride(t *testing.T) {
	repo := newFakeAuditRepo()
	svc := audit.NewService(repo)

	metaActor := uuid.MustParse("018f1000-0000-7000-8000-0000000000aa")
	override := uuid.MustParse("018f1000-0000-7000-8000-0000000000cc")

	ctx := audit.WithRequestMeta(context.Background(), audit.RequestMeta{ActorID: &metaActor})
	err := svc.Record(ctx, audit.Entry{
		ActorID:  &override,
		Action:   audit.ActionUsersCreate,
		Resource: audit.ResourceUser,
		Status:   audit.StatusSuccess,
	})
	require.NoError(t, err)

	var stored audit.Log
	for _, log := range repo.logs {
		stored = log
	}
	require.Equal(t, override, *stored.ActorID)
}

func TestGetAndList(t *testing.T) {
	repo := newFakeAuditRepo()
	svc := audit.NewService(repo)

	id := uuid.MustParse("018f1000-0000-7000-8000-0000000000dd")
	_, err := repo.Create(context.Background(), audit.Log{
		ID:       id,
		Action:   audit.ActionAuthLogin,
		Resource: audit.ResourceAuth,
		Status:   audit.StatusFailure,
		Metadata: json.RawMessage(`{}`),
	})
	require.NoError(t, err)

	got, err := svc.Get(context.Background(), id.String())
	require.NoError(t, err)
	require.Equal(t, audit.ActionAuthLogin, got.Action)
	require.Equal(t, audit.StatusFailure, got.Status)

	list, err := svc.List(context.Background(), audit.ListAuditLogsRequest{
		Request: pagination.Request{Page: 1, Limit: 20},
		Action:  audit.ActionAuthLogin,
		Status:  audit.StatusFailure,
	})
	require.NoError(t, err)
	require.Len(t, list.Items, 1)

	_, err = svc.Get(context.Background(), "not-a-uuid")
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, apperrors.As(err, &appErr))
	require.Equal(t, apperrors.TypeNotFound, appErr.Type)
}
