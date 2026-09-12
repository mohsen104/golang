package role_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/yourorg/my-golang/internal/modules/audit"
	"github.com/yourorg/my-golang/internal/modules/role"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/pagination"
)

type fakeRoleRepo struct {
	roles map[uuid.UUID]role.Role
}

func newFakeRoleRepo() *fakeRoleRepo {
	return &fakeRoleRepo{roles: make(map[uuid.UUID]role.Role)}
}

func (r *fakeRoleRepo) Create(_ context.Context, roleEntity role.Role) (role.Role, error) {
	for _, existing := range r.roles {
		if existing.Name == roleEntity.Name && !existing.IsDeleted() {
			return role.Role{}, role.ErrNameExists
		}
	}
	now := time.Now().UTC()
	roleEntity.CreatedAt = now
	roleEntity.UpdatedAt = now
	r.roles[roleEntity.ID] = roleEntity
	return roleEntity, nil
}

func (r *fakeRoleRepo) GetByID(_ context.Context, id uuid.UUID) (role.Role, error) {
	roleEntity, ok := r.roles[id]
	if !ok || roleEntity.IsDeleted() {
		return role.Role{}, role.ErrNotFound
	}
	return roleEntity, nil
}

func (r *fakeRoleRepo) GetByName(_ context.Context, name string) (role.Role, error) {
	for _, roleEntity := range r.roles {
		if roleEntity.Name == name && !roleEntity.IsDeleted() {
			return roleEntity, nil
		}
	}
	return role.Role{}, role.ErrNotFound
}

func (r *fakeRoleRepo) Update(_ context.Context, id uuid.UUID, params role.UpdateParams) (role.Role, error) {
	roleEntity, ok := r.roles[id]
	if !ok || roleEntity.IsDeleted() {
		return role.Role{}, role.ErrNotFound
	}
	if params.Name != nil {
		roleEntity.Name = *params.Name
	}
	if params.Description != nil {
		roleEntity.Description = params.Description
	}
	roleEntity.UpdatedAt = time.Now().UTC()
	r.roles[id] = roleEntity
	return roleEntity, nil
}

func (r *fakeRoleRepo) SoftDelete(_ context.Context, id uuid.UUID) error {
	roleEntity, ok := r.roles[id]
	if !ok || roleEntity.IsDeleted() {
		return role.ErrNotFound
	}
	now := time.Now().UTC()
	roleEntity.DeletedAt = &now
	r.roles[id] = roleEntity
	return nil
}

func (r *fakeRoleRepo) List(_ context.Context, _ pagination.Request) ([]role.Role, int64, error) {
	out := make([]role.Role, 0)
	for _, roleEntity := range r.roles {
		if !roleEntity.IsDeleted() {
			out = append(out, roleEntity)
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

func TestCreateRoleConflict(t *testing.T) {
	svc := role.NewService(newFakeRoleRepo(), nopTxManager{}, nopAuditor{})
	ctx := context.Background()

	created, err := svc.Create(ctx, role.CreateRoleRequest{Name: "editor"})
	require.NoError(t, err)
	require.Equal(t, "editor", created.Name)

	_, err = svc.Create(ctx, role.CreateRoleRequest{Name: "editor"})
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, apperrors.As(err, &appErr))
	require.Equal(t, apperrors.TypeConflict, appErr.Type)
}
