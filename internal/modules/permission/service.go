package permission

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/yourorg/my-golang/internal/platform/utils"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/pagination"
)

// Service defines the permission use cases.
type Service interface {
	Create(ctx context.Context, req CreatePermissionRequest) (PermissionResponse, error)
	Get(ctx context.Context, id string) (PermissionResponse, error)
	Update(ctx context.Context, id string, req UpdatePermissionRequest) (PermissionResponse, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, req ListPermissionsRequest) (PermissionListResponse, error)
}

type service struct {
	repo Repository
}

// NewService creates a new permission Service.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, req CreatePermissionRequest) (PermissionResponse, error) {
	if err := s.ensureKeyAvailable(ctx, req.Key, nil); err != nil {
		return PermissionResponse{}, err
	}

	id, err := utils.NewUUIDv7()
	if err != nil {
		return PermissionResponse{}, apperrors.NewInternalError(err)
	}

	created, err := s.repo.Create(ctx, Permission{
		BaseModel:   utils.BaseModel{ID: id},
		Key:         req.Key,
		Description: req.Description,
	})
	if err != nil {
		if errors.Is(err, ErrKeyExists) {
			return PermissionResponse{}, apperrors.NewConflictError("a permission with this key already exists")
		}
		return PermissionResponse{}, apperrors.NewInternalError(err)
	}

	return ToPermissionResponse(created), nil
}

func (s *service) Get(ctx context.Context, id string) (PermissionResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return PermissionResponse{}, apperrors.NewNotFoundError("permission not found")
	}

	p, err := s.repo.GetByID(ctx, uid)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return PermissionResponse{}, apperrors.NewNotFoundError("permission not found")
		}
		return PermissionResponse{}, apperrors.NewInternalError(err)
	}

	return ToPermissionResponse(p), nil
}

func (s *service) Update(ctx context.Context, id string, req UpdatePermissionRequest) (PermissionResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return PermissionResponse{}, apperrors.NewNotFoundError("permission not found")
	}

	if req.Key != nil {
		if err := s.ensureKeyAvailable(ctx, *req.Key, &uid); err != nil {
			return PermissionResponse{}, err
		}
	}

	updated, err := s.repo.Update(ctx, uid, UpdateParams{
		Key:         req.Key,
		Description: req.Description,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			return PermissionResponse{}, apperrors.NewNotFoundError("permission not found")
		case errors.Is(err, ErrKeyExists):
			return PermissionResponse{}, apperrors.NewConflictError("a permission with this key already exists")
		default:
			return PermissionResponse{}, apperrors.NewInternalError(err)
		}
	}

	return ToPermissionResponse(updated), nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return apperrors.NewNotFoundError("permission not found")
	}

	if err := s.repo.SoftDelete(ctx, uid); err != nil {
		if errors.Is(err, ErrNotFound) {
			return apperrors.NewNotFoundError("permission not found")
		}
		return apperrors.NewInternalError(err)
	}

	return nil
}

func (s *service) List(ctx context.Context, req ListPermissionsRequest) (PermissionListResponse, error) {
	r := req.Request
	r.Normalize()
	r.SortBy = pagination.AllowedSortColumn(r.SortBy, AllowedSortColumns, DefaultSortColumn)

	permissions, total, err := s.repo.List(ctx, r)
	if err != nil {
		return PermissionListResponse{}, apperrors.NewInternalError(err)
	}

	return pagination.NewResult(ToPermissionResponseList(permissions), r, total), nil
}

func (s *service) ensureKeyAvailable(ctx context.Context, key string, excludeID *uuid.UUID) error {
	existing, err := s.repo.GetByKey(ctx, key)
	switch {
	case err == nil:
		if excludeID == nil || existing.ID != *excludeID {
			return apperrors.NewConflictError("a permission with this key already exists")
		}
		return nil
	case errors.Is(err, ErrNotFound):
		return nil
	default:
		return apperrors.NewInternalError(err)
	}
}
