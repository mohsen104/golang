package role

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/yourorg/my-golang/internal/platform/utils"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/pagination"
)

// Service defines the role use cases.
type Service interface {
	Create(ctx context.Context, req CreateRoleRequest) (RoleResponse, error)
	Get(ctx context.Context, id string) (RoleResponse, error)
	Update(ctx context.Context, id string, req UpdateRoleRequest) (RoleResponse, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, req ListRolesRequest) (RoleListResponse, error)
}

type service struct {
	repo Repository
}

// NewService creates a new role Service.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, req CreateRoleRequest) (RoleResponse, error) {
	if err := s.ensureNameAvailable(ctx, req.Name, nil); err != nil {
		return RoleResponse{}, err
	}

	id, err := utils.NewUUIDv7()
	if err != nil {
		return RoleResponse{}, apperrors.NewInternalError(err)
	}

	created, err := s.repo.Create(ctx, Role{
		BaseModel:   utils.BaseModel{ID: id},
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		if errors.Is(err, ErrNameExists) {
			return RoleResponse{}, apperrors.NewConflictError("a role with this name already exists")
		}
		return RoleResponse{}, apperrors.NewInternalError(err)
	}

	return ToRoleResponse(created), nil
}

func (s *service) Get(ctx context.Context, id string) (RoleResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return RoleResponse{}, apperrors.NewNotFoundError("role not found")
	}

	role, err := s.repo.GetByID(ctx, uid)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return RoleResponse{}, apperrors.NewNotFoundError("role not found")
		}
		return RoleResponse{}, apperrors.NewInternalError(err)
	}

	return ToRoleResponse(role), nil
}

func (s *service) Update(ctx context.Context, id string, req UpdateRoleRequest) (RoleResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return RoleResponse{}, apperrors.NewNotFoundError("role not found")
	}

	if req.Name != nil {
		if err := s.ensureNameAvailable(ctx, *req.Name, &uid); err != nil {
			return RoleResponse{}, err
		}
	}

	updated, err := s.repo.Update(ctx, uid, UpdateParams{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			return RoleResponse{}, apperrors.NewNotFoundError("role not found")
		case errors.Is(err, ErrNameExists):
			return RoleResponse{}, apperrors.NewConflictError("a role with this name already exists")
		default:
			return RoleResponse{}, apperrors.NewInternalError(err)
		}
	}

	return ToRoleResponse(updated), nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return apperrors.NewNotFoundError("role not found")
	}

	if err := s.repo.SoftDelete(ctx, uid); err != nil {
		if errors.Is(err, ErrNotFound) {
			return apperrors.NewNotFoundError("role not found")
		}
		return apperrors.NewInternalError(err)
	}

	return nil
}

func (s *service) List(ctx context.Context, req ListRolesRequest) (RoleListResponse, error) {
	r := req.Request
	r.Normalize()
	r.SortBy = pagination.AllowedSortColumn(r.SortBy, AllowedSortColumns, DefaultSortColumn)

	roles, total, err := s.repo.List(ctx, r)
	if err != nil {
		return RoleListResponse{}, apperrors.NewInternalError(err)
	}

	return pagination.NewResult(ToRoleResponseList(roles), r, total), nil
}

func (s *service) ensureNameAvailable(ctx context.Context, name string, excludeID *uuid.UUID) error {
	existing, err := s.repo.GetByName(ctx, name)
	switch {
	case err == nil:
		if excludeID == nil || existing.ID != *excludeID {
			return apperrors.NewConflictError("a role with this name already exists")
		}
		return nil
	case errors.Is(err, ErrNotFound):
		return nil
	default:
		return apperrors.NewInternalError(err)
	}
}
