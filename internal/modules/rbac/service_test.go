package rbac_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/yourorg/my-golang/internal/modules/rbac"
	"github.com/yourorg/my-golang/internal/modules/user"
	"github.com/yourorg/my-golang/internal/platform/utils"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/pagination"
)

type fakeUserRepo struct {
	byID map[uuid.UUID]user.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{byID: make(map[uuid.UUID]user.User)}
}

func (r *fakeUserRepo) Create(_ context.Context, u user.User) (user.User, error) {
	r.byID[u.ID] = u
	return u, nil
}

func (r *fakeUserRepo) GetByID(_ context.Context, id uuid.UUID) (user.User, error) {
	u, ok := r.byID[id]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	return u, nil
}

func (r *fakeUserRepo) GetByEmail(context.Context, string) (user.User, error) {
	return user.User{}, user.ErrNotFound
}

func (r *fakeUserRepo) Update(context.Context, uuid.UUID, user.UpdateParams) (user.User, error) {
	return user.User{}, user.ErrNotFound
}

func (r *fakeUserRepo) SoftDelete(context.Context, uuid.UUID) error {
	return user.ErrNotFound
}

func (r *fakeUserRepo) List(context.Context, pagination.Request) ([]user.User, int64, error) {
	return nil, 0, nil
}

type fakeRBACRepo struct {
	roles           map[uuid.UUID]rbac.Role
	permissions     map[uuid.UUID]rbac.Permission
	userRoles       map[string]struct{}
	rolePermissions map[string]struct{}
}

func newFakeRBACRepo() *fakeRBACRepo {
	return &fakeRBACRepo{
		roles:           make(map[uuid.UUID]rbac.Role),
		permissions:     make(map[uuid.UUID]rbac.Permission),
		userRoles:       make(map[string]struct{}),
		rolePermissions: make(map[string]struct{}),
	}
}

func assignmentKey(a, b uuid.UUID) string {
	return a.String() + ":" + b.String()
}

func (r *fakeRBACRepo) CreateRole(_ context.Context, role rbac.Role) (rbac.Role, error) {
	for _, existing := range r.roles {
		if existing.Name == role.Name && !existing.IsDeleted() {
			return rbac.Role{}, rbac.ErrRoleNameExists
		}
	}
	now := time.Now().UTC()
	role.CreatedAt = now
	role.UpdatedAt = now
	r.roles[role.ID] = role
	return role, nil
}

func (r *fakeRBACRepo) GetRoleByID(_ context.Context, id uuid.UUID) (rbac.Role, error) {
	role, ok := r.roles[id]
	if !ok || role.IsDeleted() {
		return rbac.Role{}, rbac.ErrRoleNotFound
	}
	return role, nil
}

func (r *fakeRBACRepo) GetRoleByName(_ context.Context, name string) (rbac.Role, error) {
	for _, role := range r.roles {
		if role.Name == name && !role.IsDeleted() {
			return role, nil
		}
	}
	return rbac.Role{}, rbac.ErrRoleNotFound
}

func (r *fakeRBACRepo) UpdateRole(_ context.Context, id uuid.UUID, params rbac.RoleUpdateParams) (rbac.Role, error) {
	role, ok := r.roles[id]
	if !ok || role.IsDeleted() {
		return rbac.Role{}, rbac.ErrRoleNotFound
	}
	if params.Name != nil {
		role.Name = *params.Name
	}
	if params.Description != nil {
		role.Description = params.Description
	}
	role.UpdatedAt = time.Now().UTC()
	r.roles[id] = role
	return role, nil
}

func (r *fakeRBACRepo) SoftDeleteRole(_ context.Context, id uuid.UUID) error {
	role, ok := r.roles[id]
	if !ok || role.IsDeleted() {
		return rbac.ErrRoleNotFound
	}
	now := time.Now().UTC()
	role.DeletedAt = &now
	r.roles[id] = role
	return nil
}

func (r *fakeRBACRepo) ListRoles(_ context.Context, _ pagination.Request) ([]rbac.Role, int64, error) {
	out := make([]rbac.Role, 0)
	for _, role := range r.roles {
		if !role.IsDeleted() {
			out = append(out, role)
		}
	}
	return out, int64(len(out)), nil
}

func (r *fakeRBACRepo) CreatePermission(_ context.Context, p rbac.Permission) (rbac.Permission, error) {
	for _, existing := range r.permissions {
		if existing.Key == p.Key && !existing.IsDeleted() {
			return rbac.Permission{}, rbac.ErrPermissionKeyExists
		}
	}
	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	r.permissions[p.ID] = p
	return p, nil
}

func (r *fakeRBACRepo) GetPermissionByID(_ context.Context, id uuid.UUID) (rbac.Permission, error) {
	p, ok := r.permissions[id]
	if !ok || p.IsDeleted() {
		return rbac.Permission{}, rbac.ErrPermissionNotFound
	}
	return p, nil
}

func (r *fakeRBACRepo) GetPermissionByKey(_ context.Context, key string) (rbac.Permission, error) {
	for _, p := range r.permissions {
		if p.Key == key && !p.IsDeleted() {
			return p, nil
		}
	}
	return rbac.Permission{}, rbac.ErrPermissionNotFound
}

func (r *fakeRBACRepo) UpdatePermission(_ context.Context, id uuid.UUID, params rbac.PermissionUpdateParams) (rbac.Permission, error) {
	p, ok := r.permissions[id]
	if !ok || p.IsDeleted() {
		return rbac.Permission{}, rbac.ErrPermissionNotFound
	}
	if params.Key != nil {
		p.Key = *params.Key
	}
	if params.Description != nil {
		p.Description = params.Description
	}
	p.UpdatedAt = time.Now().UTC()
	r.permissions[id] = p
	return p, nil
}

func (r *fakeRBACRepo) SoftDeletePermission(_ context.Context, id uuid.UUID) error {
	p, ok := r.permissions[id]
	if !ok || p.IsDeleted() {
		return rbac.ErrPermissionNotFound
	}
	now := time.Now().UTC()
	p.DeletedAt = &now
	r.permissions[id] = p
	return nil
}

func (r *fakeRBACRepo) ListPermissions(_ context.Context, _ pagination.Request) ([]rbac.Permission, int64, error) {
	out := make([]rbac.Permission, 0)
	for _, p := range r.permissions {
		if !p.IsDeleted() {
			out = append(out, p)
		}
	}
	return out, int64(len(out)), nil
}

func (r *fakeRBACRepo) AssignUserRole(_ context.Context, userID, roleID uuid.UUID) error {
	key := assignmentKey(userID, roleID)
	if _, ok := r.userRoles[key]; ok {
		return rbac.ErrAssignmentExists
	}
	r.userRoles[key] = struct{}{}
	return nil
}

func (r *fakeRBACRepo) RevokeUserRole(_ context.Context, userID, roleID uuid.UUID) error {
	key := assignmentKey(userID, roleID)
	if _, ok := r.userRoles[key]; !ok {
		return rbac.ErrAssignmentNotFound
	}
	delete(r.userRoles, key)
	return nil
}

func (r *fakeRBACRepo) AssignRolePermission(_ context.Context, roleID, permissionID uuid.UUID) error {
	key := assignmentKey(roleID, permissionID)
	if _, ok := r.rolePermissions[key]; ok {
		return rbac.ErrAssignmentExists
	}
	r.rolePermissions[key] = struct{}{}
	return nil
}

func (r *fakeRBACRepo) RevokeRolePermission(_ context.Context, roleID, permissionID uuid.UUID) error {
	key := assignmentKey(roleID, permissionID)
	if _, ok := r.rolePermissions[key]; !ok {
		return rbac.ErrAssignmentNotFound
	}
	delete(r.rolePermissions, key)
	return nil
}

func (r *fakeRBACRepo) UserHasPermission(_ context.Context, userID uuid.UUID, key string) (bool, error) {
	for ur := range r.userRoles {
		for roleID, role := range r.roles {
			if role.IsDeleted() {
				continue
			}
			if ur != assignmentKey(userID, roleID) {
				continue
			}
			for pid, p := range r.permissions {
				if p.IsDeleted() || p.Key != key {
					continue
				}
				if _, ok := r.rolePermissions[assignmentKey(roleID, pid)]; ok {
					return true, nil
				}
			}
		}
	}
	return false, nil
}

func TestRoleCRUDAndAssignments(t *testing.T) {
	repo := newFakeRBACRepo()
	users := newFakeUserRepo()
	svc := rbac.NewService(repo, users)
	ctx := context.Background()

	role, err := svc.CreateRole(ctx, rbac.CreateRoleRequest{Name: "editor"})
	require.NoError(t, err)
	require.Equal(t, "editor", role.Name)

	_, err = svc.CreateRole(ctx, rbac.CreateRoleRequest{Name: "editor"})
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, apperrors.As(err, &appErr))
	require.Equal(t, apperrors.TypeConflict, appErr.Type)

	perm, err := svc.CreatePermission(ctx, rbac.CreatePermissionRequest{Key: "users.read"})
	require.NoError(t, err)

	require.NoError(t, svc.AssignRolePermission(ctx, role.ID, rbac.AssignPermissionRequest{
		PermissionID: perm.ID,
	}))

	userID, err := utils.NewUUIDv7()
	require.NoError(t, err)
	_, err = users.Create(ctx, user.User{BaseModel: utils.BaseModel{ID: userID}, Email: "a@b.com"})
	require.NoError(t, err)

	require.NoError(t, svc.AssignUserRole(ctx, userID.String(), rbac.AssignRoleRequest{RoleID: role.ID}))

	has, err := svc.HasPermission(ctx, userID, "users.read")
	require.NoError(t, err)
	require.True(t, has)

	has, err = svc.HasPermission(ctx, userID, "users.delete")
	require.NoError(t, err)
	require.False(t, has)

	require.NoError(t, svc.RevokeUserRole(ctx, userID.String(), role.ID))
	has, err = svc.HasPermission(ctx, userID, "users.read")
	require.NoError(t, err)
	require.False(t, has)
}

func TestAssignUserRoleRequiresExistingUser(t *testing.T) {
	svc := rbac.NewService(newFakeRBACRepo(), newFakeUserRepo())
	role, err := svc.CreateRole(context.Background(), rbac.CreateRoleRequest{Name: "viewer"})
	require.NoError(t, err)

	missing := uuid.MustParse("018f1000-0000-7000-8000-000000000099")
	err = svc.AssignUserRole(context.Background(), missing.String(), rbac.AssignRoleRequest{RoleID: role.ID})
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, apperrors.As(err, &appErr))
	require.Equal(t, apperrors.TypeNotFound, appErr.Type)
}
