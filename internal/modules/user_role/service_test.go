package userrole_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/yourorg/my-golang/internal/modules/audit"
	"github.com/yourorg/my-golang/internal/modules/permission"
	"github.com/yourorg/my-golang/internal/modules/role"
	rolepermission "github.com/yourorg/my-golang/internal/modules/role_permission"
	"github.com/yourorg/my-golang/internal/modules/user"
	userrole "github.com/yourorg/my-golang/internal/modules/user_role"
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

type fakeRoleRepo struct {
	roles map[uuid.UUID]role.Role
}

func newFakeRoleRepo() *fakeRoleRepo {
	return &fakeRoleRepo{roles: make(map[uuid.UUID]role.Role)}
}

func (r *fakeRoleRepo) Create(_ context.Context, roleEntity role.Role) (role.Role, error) {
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

func (r *fakeRoleRepo) Update(context.Context, uuid.UUID, role.UpdateParams) (role.Role, error) {
	return role.Role{}, role.ErrNotFound
}

func (r *fakeRoleRepo) SoftDelete(context.Context, uuid.UUID) error {
	return role.ErrNotFound
}

func (r *fakeRoleRepo) List(context.Context, pagination.Request) ([]role.Role, int64, error) {
	return nil, 0, nil
}

type fakePermissionRepo struct {
	permissions map[uuid.UUID]permission.Permission
}

func newFakePermissionRepo() *fakePermissionRepo {
	return &fakePermissionRepo{permissions: make(map[uuid.UUID]permission.Permission)}
}

func (r *fakePermissionRepo) Create(_ context.Context, p permission.Permission) (permission.Permission, error) {
	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	r.permissions[p.ID] = p
	return p, nil
}

func (r *fakePermissionRepo) GetByID(_ context.Context, id uuid.UUID) (permission.Permission, error) {
	p, ok := r.permissions[id]
	if !ok || p.IsDeleted() {
		return permission.Permission{}, permission.ErrNotFound
	}
	return p, nil
}

func (r *fakePermissionRepo) GetByKey(_ context.Context, key string) (permission.Permission, error) {
	for _, p := range r.permissions {
		if p.Key == key && !p.IsDeleted() {
			return p, nil
		}
	}
	return permission.Permission{}, permission.ErrNotFound
}

func (r *fakePermissionRepo) Update(context.Context, uuid.UUID, permission.UpdateParams) (permission.Permission, error) {
	return permission.Permission{}, permission.ErrNotFound
}

func (r *fakePermissionRepo) SoftDelete(context.Context, uuid.UUID) error {
	return permission.ErrNotFound
}

func (r *fakePermissionRepo) List(context.Context, pagination.Request) ([]permission.Permission, int64, error) {
	return nil, 0, nil
}

type fakeUserRoleRepo struct {
	userRoles       map[string]struct{}
	rolePermissions map[string]struct{}
	roles           *fakeRoleRepo
	permissions     *fakePermissionRepo
}

func newFakeUserRoleRepo(roles *fakeRoleRepo, permissions *fakePermissionRepo) *fakeUserRoleRepo {
	return &fakeUserRoleRepo{
		userRoles:       make(map[string]struct{}),
		rolePermissions: make(map[string]struct{}),
		roles:           roles,
		permissions:     permissions,
	}
}

func assignmentKey(a, b uuid.UUID) string {
	return a.String() + ":" + b.String()
}

func (r *fakeUserRoleRepo) Assign(_ context.Context, userID, roleID uuid.UUID) error {
	key := assignmentKey(userID, roleID)
	if _, ok := r.userRoles[key]; ok {
		return userrole.ErrAssignmentExists
	}
	r.userRoles[key] = struct{}{}
	return nil
}

func (r *fakeUserRoleRepo) Revoke(_ context.Context, userID, roleID uuid.UUID) error {
	key := assignmentKey(userID, roleID)
	if _, ok := r.userRoles[key]; !ok {
		return userrole.ErrAssignmentNotFound
	}
	delete(r.userRoles, key)
	return nil
}

func (r *fakeUserRoleRepo) UserHasPermission(_ context.Context, userID uuid.UUID, key string) (bool, error) {
	for ur := range r.userRoles {
		for roleID, roleEntity := range r.roles.roles {
			if roleEntity.IsDeleted() {
				continue
			}
			if ur != assignmentKey(userID, roleID) {
				continue
			}
			for pid, p := range r.permissions.permissions {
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

type fakeRolePermissionRepo struct {
	shared *fakeUserRoleRepo
}

func newFakeRolePermissionRepo(shared *fakeUserRoleRepo) *fakeRolePermissionRepo {
	return &fakeRolePermissionRepo{shared: shared}
}

func (r *fakeRolePermissionRepo) Assign(_ context.Context, roleID, permissionID uuid.UUID) error {
	key := assignmentKey(roleID, permissionID)
	if _, ok := r.shared.rolePermissions[key]; ok {
		return rolepermission.ErrAssignmentExists
	}
	r.shared.rolePermissions[key] = struct{}{}
	return nil
}

func (r *fakeRolePermissionRepo) Revoke(_ context.Context, roleID, permissionID uuid.UUID) error {
	key := assignmentKey(roleID, permissionID)
	if _, ok := r.shared.rolePermissions[key]; !ok {
		return rolepermission.ErrAssignmentNotFound
	}
	delete(r.shared.rolePermissions, key)
	return nil
}

type nopTxManager struct{}

func (nopTxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

type nopAuditor struct{}

func (nopAuditor) Record(context.Context, audit.Entry) error { return nil }

func TestRoleCRUDAndAssignments(t *testing.T) {
	roles := newFakeRoleRepo()
	permissions := newFakePermissionRepo()
	users := newFakeUserRepo()
	userRoleRepo := newFakeUserRoleRepo(roles, permissions)
	rolePermissionRepo := newFakeRolePermissionRepo(userRoleRepo)

	roleSvc := role.NewService(roles, nopTxManager{}, nopAuditor{})
	permissionSvc := permission.NewService(permissions, nopTxManager{}, nopAuditor{})
	rolePermissionSvc := rolepermission.NewService(rolePermissionRepo, roles, permissions, nopTxManager{}, nopAuditor{})
	userRoleSvc := userrole.NewService(userRoleRepo, users, roles, nopTxManager{}, nopAuditor{})
	ctx := context.Background()

	createdRole, err := roleSvc.Create(ctx, role.CreateRoleRequest{Name: "editor"})
	require.NoError(t, err)
	require.Equal(t, "editor", createdRole.Name)

	_, err = roleSvc.Create(ctx, role.CreateRoleRequest{Name: "editor"})
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, apperrors.As(err, &appErr))
	require.Equal(t, apperrors.TypeConflict, appErr.Type)

	perm, err := permissionSvc.Create(ctx, permission.CreatePermissionRequest{Key: "users.read"})
	require.NoError(t, err)

	require.NoError(t, rolePermissionSvc.Assign(ctx, createdRole.ID, rolepermission.AssignPermissionRequest{
		PermissionID: perm.ID,
	}))

	userID, err := utils.NewUUIDv7()
	require.NoError(t, err)
	_, err = users.Create(ctx, user.User{BaseModel: utils.BaseModel{ID: userID}, Email: "a@b.com"})
	require.NoError(t, err)

	require.NoError(t, userRoleSvc.Assign(ctx, userID.String(), userrole.AssignRoleRequest{RoleID: createdRole.ID}))

	has, err := userRoleSvc.HasPermission(ctx, userID, "users.read")
	require.NoError(t, err)
	require.True(t, has)

	has, err = userRoleSvc.HasPermission(ctx, userID, "users.delete")
	require.NoError(t, err)
	require.False(t, has)

	require.NoError(t, userRoleSvc.Revoke(ctx, userID.String(), createdRole.ID))
	has, err = userRoleSvc.HasPermission(ctx, userID, "users.read")
	require.NoError(t, err)
	require.False(t, has)
}

func TestAssignUserRoleRequiresExistingUser(t *testing.T) {
	roles := newFakeRoleRepo()
	permissions := newFakePermissionRepo()
	userRoleRepo := newFakeUserRoleRepo(roles, permissions)
	roleSvc := role.NewService(roles, nopTxManager{}, nopAuditor{})
	userRoleSvc := userrole.NewService(userRoleRepo, newFakeUserRepo(), roles, nopTxManager{}, nopAuditor{})

	createdRole, err := roleSvc.Create(context.Background(), role.CreateRoleRequest{Name: "viewer"})
	require.NoError(t, err)

	missing := uuid.MustParse("018f1000-0000-7000-8000-000000000099")
	err = userRoleSvc.Assign(context.Background(), missing.String(), userrole.AssignRoleRequest{RoleID: createdRole.ID})
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, apperrors.As(err, &appErr))
	require.Equal(t, apperrors.TypeNotFound, appErr.Type)
}
