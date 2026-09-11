package rbac

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/yourorg/my-golang/internal/modules/user"
	"github.com/yourorg/my-golang/internal/platform/utils"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/pagination"
)

// Service defines the RBAC use cases.
type Service interface {
	CreateRole(ctx context.Context, req CreateRoleRequest) (RoleResponse, error)
	GetRole(ctx context.Context, id string) (RoleResponse, error)
	UpdateRole(ctx context.Context, id string, req UpdateRoleRequest) (RoleResponse, error)
	DeleteRole(ctx context.Context, id string) error
	ListRoles(ctx context.Context, req ListRolesRequest) (RoleListResponse, error)

	CreatePermission(ctx context.Context, req CreatePermissionRequest) (PermissionResponse, error)
	GetPermission(ctx context.Context, id string) (PermissionResponse, error)
	UpdatePermission(ctx context.Context, id string, req UpdatePermissionRequest) (PermissionResponse, error)
	DeletePermission(ctx context.Context, id string) error
	ListPermissions(ctx context.Context, req ListPermissionsRequest) (PermissionListResponse, error)

	AssignUserRole(ctx context.Context, userID string, req AssignRoleRequest) error
	RevokeUserRole(ctx context.Context, userID, roleID string) error
	AssignRolePermission(ctx context.Context, roleID string, req AssignPermissionRequest) error
	RevokeRolePermission(ctx context.Context, roleID, permissionID string) error

	HasPermission(ctx context.Context, userID uuid.UUID, key string) (bool, error)
}

type service struct {
	repo  Repository
	users user.Repository
}

// NewService creates a new RBAC Service.
func NewService(repo Repository, users user.Repository) Service {
	return &service{repo: repo, users: users}
}

func (s *service) CreateRole(ctx context.Context, req CreateRoleRequest) (RoleResponse, error) {
	if err := s.ensureRoleNameAvailable(ctx, req.Name, nil); err != nil {
		return RoleResponse{}, err
	}

	id, err := utils.NewUUIDv7()
	if err != nil {
		return RoleResponse{}, apperrors.NewInternalError(err)
	}

	created, err := s.repo.CreateRole(ctx, Role{
		BaseModel:   utils.BaseModel{ID: id},
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		if errors.Is(err, ErrRoleNameExists) {
			return RoleResponse{}, apperrors.NewConflictError("a role with this name already exists")
		}
		return RoleResponse{}, apperrors.NewInternalError(err)
	}

	return ToRoleResponse(created), nil
}

func (s *service) GetRole(ctx context.Context, id string) (RoleResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return RoleResponse{}, apperrors.NewNotFoundError("role not found")
	}

	role, err := s.repo.GetRoleByID(ctx, uid)
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			return RoleResponse{}, apperrors.NewNotFoundError("role not found")
		}
		return RoleResponse{}, apperrors.NewInternalError(err)
	}

	return ToRoleResponse(role), nil
}

func (s *service) UpdateRole(ctx context.Context, id string, req UpdateRoleRequest) (RoleResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return RoleResponse{}, apperrors.NewNotFoundError("role not found")
	}

	if req.Name != nil {
		if err := s.ensureRoleNameAvailable(ctx, *req.Name, &uid); err != nil {
			return RoleResponse{}, err
		}
	}

	updated, err := s.repo.UpdateRole(ctx, uid, RoleUpdateParams{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrRoleNotFound):
			return RoleResponse{}, apperrors.NewNotFoundError("role not found")
		case errors.Is(err, ErrRoleNameExists):
			return RoleResponse{}, apperrors.NewConflictError("a role with this name already exists")
		default:
			return RoleResponse{}, apperrors.NewInternalError(err)
		}
	}

	return ToRoleResponse(updated), nil
}

func (s *service) DeleteRole(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return apperrors.NewNotFoundError("role not found")
	}

	if err := s.repo.SoftDeleteRole(ctx, uid); err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			return apperrors.NewNotFoundError("role not found")
		}
		return apperrors.NewInternalError(err)
	}

	return nil
}

func (s *service) ListRoles(ctx context.Context, req ListRolesRequest) (RoleListResponse, error) {
	r := req.Request
	r.Normalize()
	r.SortBy = pagination.AllowedSortColumn(r.SortBy, AllowedRoleSortColumns, DefaultSortColumn)

	roles, total, err := s.repo.ListRoles(ctx, r)
	if err != nil {
		return RoleListResponse{}, apperrors.NewInternalError(err)
	}

	return pagination.NewResult(ToRoleResponseList(roles), r, total), nil
}

func (s *service) CreatePermission(ctx context.Context, req CreatePermissionRequest) (PermissionResponse, error) {
	if err := s.ensurePermissionKeyAvailable(ctx, req.Key, nil); err != nil {
		return PermissionResponse{}, err
	}

	id, err := utils.NewUUIDv7()
	if err != nil {
		return PermissionResponse{}, apperrors.NewInternalError(err)
	}

	created, err := s.repo.CreatePermission(ctx, Permission{
		BaseModel:   utils.BaseModel{ID: id},
		Key:         req.Key,
		Description: req.Description,
	})
	if err != nil {
		if errors.Is(err, ErrPermissionKeyExists) {
			return PermissionResponse{}, apperrors.NewConflictError("a permission with this key already exists")
		}
		return PermissionResponse{}, apperrors.NewInternalError(err)
	}

	return ToPermissionResponse(created), nil
}

func (s *service) GetPermission(ctx context.Context, id string) (PermissionResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return PermissionResponse{}, apperrors.NewNotFoundError("permission not found")
	}

	permission, err := s.repo.GetPermissionByID(ctx, uid)
	if err != nil {
		if errors.Is(err, ErrPermissionNotFound) {
			return PermissionResponse{}, apperrors.NewNotFoundError("permission not found")
		}
		return PermissionResponse{}, apperrors.NewInternalError(err)
	}

	return ToPermissionResponse(permission), nil
}

func (s *service) UpdatePermission(ctx context.Context, id string, req UpdatePermissionRequest) (PermissionResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return PermissionResponse{}, apperrors.NewNotFoundError("permission not found")
	}

	if req.Key != nil {
		if err := s.ensurePermissionKeyAvailable(ctx, *req.Key, &uid); err != nil {
			return PermissionResponse{}, err
		}
	}

	updated, err := s.repo.UpdatePermission(ctx, uid, PermissionUpdateParams{
		Key:         req.Key,
		Description: req.Description,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrPermissionNotFound):
			return PermissionResponse{}, apperrors.NewNotFoundError("permission not found")
		case errors.Is(err, ErrPermissionKeyExists):
			return PermissionResponse{}, apperrors.NewConflictError("a permission with this key already exists")
		default:
			return PermissionResponse{}, apperrors.NewInternalError(err)
		}
	}

	return ToPermissionResponse(updated), nil
}

func (s *service) DeletePermission(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return apperrors.NewNotFoundError("permission not found")
	}

	if err := s.repo.SoftDeletePermission(ctx, uid); err != nil {
		if errors.Is(err, ErrPermissionNotFound) {
			return apperrors.NewNotFoundError("permission not found")
		}
		return apperrors.NewInternalError(err)
	}

	return nil
}

func (s *service) ListPermissions(ctx context.Context, req ListPermissionsRequest) (PermissionListResponse, error) {
	r := req.Request
	r.Normalize()
	r.SortBy = pagination.AllowedSortColumn(r.SortBy, AllowedPermissionSortColumns, DefaultSortColumn)

	permissions, total, err := s.repo.ListPermissions(ctx, r)
	if err != nil {
		return PermissionListResponse{}, apperrors.NewInternalError(err)
	}

	return pagination.NewResult(ToPermissionResponseList(permissions), r, total), nil
}

func (s *service) AssignUserRole(ctx context.Context, userID string, req AssignRoleRequest) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return apperrors.NewNotFoundError("user not found")
	}

	roleID, err := uuid.Parse(req.RoleID)
	if err != nil {
		return apperrors.NewNotFoundError("role not found")
	}

	if _, err := s.users.GetByID(ctx, uid); err != nil {
		if errors.Is(err, user.ErrNotFound) {
			return apperrors.NewNotFoundError("user not found")
		}
		return apperrors.NewInternalError(err)
	}

	if _, err := s.repo.GetRoleByID(ctx, roleID); err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			return apperrors.NewNotFoundError("role not found")
		}
		return apperrors.NewInternalError(err)
	}

	if err := s.repo.AssignUserRole(ctx, uid, roleID); err != nil {
		if errors.Is(err, ErrAssignmentExists) {
			return apperrors.NewConflictError("role is already assigned to this user")
		}
		return apperrors.NewInternalError(err)
	}

	return nil
}

func (s *service) RevokeUserRole(ctx context.Context, userID, roleID string) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return apperrors.NewNotFoundError("user not found")
	}

	rid, err := uuid.Parse(roleID)
	if err != nil {
		return apperrors.NewNotFoundError("role not found")
	}

	if err := s.repo.RevokeUserRole(ctx, uid, rid); err != nil {
		if errors.Is(err, ErrAssignmentNotFound) {
			return apperrors.NewNotFoundError("role assignment not found")
		}
		return apperrors.NewInternalError(err)
	}

	return nil
}

func (s *service) AssignRolePermission(ctx context.Context, roleID string, req AssignPermissionRequest) error {
	rid, err := uuid.Parse(roleID)
	if err != nil {
		return apperrors.NewNotFoundError("role not found")
	}

	pid, err := uuid.Parse(req.PermissionID)
	if err != nil {
		return apperrors.NewNotFoundError("permission not found")
	}

	if _, err := s.repo.GetRoleByID(ctx, rid); err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			return apperrors.NewNotFoundError("role not found")
		}
		return apperrors.NewInternalError(err)
	}

	if _, err := s.repo.GetPermissionByID(ctx, pid); err != nil {
		if errors.Is(err, ErrPermissionNotFound) {
			return apperrors.NewNotFoundError("permission not found")
		}
		return apperrors.NewInternalError(err)
	}

	if err := s.repo.AssignRolePermission(ctx, rid, pid); err != nil {
		if errors.Is(err, ErrAssignmentExists) {
			return apperrors.NewConflictError("permission is already assigned to this role")
		}
		return apperrors.NewInternalError(err)
	}

	return nil
}

func (s *service) RevokeRolePermission(ctx context.Context, roleID, permissionID string) error {
	rid, err := uuid.Parse(roleID)
	if err != nil {
		return apperrors.NewNotFoundError("role not found")
	}

	pid, err := uuid.Parse(permissionID)
	if err != nil {
		return apperrors.NewNotFoundError("permission not found")
	}

	if err := s.repo.RevokeRolePermission(ctx, rid, pid); err != nil {
		if errors.Is(err, ErrAssignmentNotFound) {
			return apperrors.NewNotFoundError("permission assignment not found")
		}
		return apperrors.NewInternalError(err)
	}

	return nil
}

func (s *service) HasPermission(ctx context.Context, userID uuid.UUID, key string) (bool, error) {
	has, err := s.repo.UserHasPermission(ctx, userID, key)
	if err != nil {
		return false, apperrors.NewInternalError(err)
	}
	return has, nil
}

func (s *service) ensureRoleNameAvailable(ctx context.Context, name string, excludeID *uuid.UUID) error {
	existing, err := s.repo.GetRoleByName(ctx, name)
	switch {
	case err == nil:
		if excludeID == nil || existing.ID != *excludeID {
			return apperrors.NewConflictError("a role with this name already exists")
		}
		return nil
	case errors.Is(err, ErrRoleNotFound):
		return nil
	default:
		return apperrors.NewInternalError(err)
	}
}

func (s *service) ensurePermissionKeyAvailable(ctx context.Context, key string, excludeID *uuid.UUID) error {
	existing, err := s.repo.GetPermissionByKey(ctx, key)
	switch {
	case err == nil:
		if excludeID == nil || existing.ID != *excludeID {
			return apperrors.NewConflictError("a permission with this key already exists")
		}
		return nil
	case errors.Is(err, ErrPermissionNotFound):
		return nil
	default:
		return apperrors.NewInternalError(err)
	}
}
