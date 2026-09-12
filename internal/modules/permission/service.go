package permission

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/yourorg/my-golang/internal/modules/audit"
	"github.com/yourorg/my-golang/internal/platform/database"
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
	repo    Repository
	tx      database.TxManager
	auditor audit.Recorder
}

// NewService creates a new permission Service.
func NewService(repo Repository, tx database.TxManager, auditor audit.Recorder) Service {
	return &service{repo: repo, tx: tx, auditor: auditor}
}

func (s *service) Create(ctx context.Context, req CreatePermissionRequest) (PermissionResponse, error) {
	if err := s.ensureKeyAvailable(ctx, req.Key, nil); err != nil {
		return PermissionResponse{}, err
	}

	id, err := utils.NewUUIDv7()
	if err != nil {
		return PermissionResponse{}, apperrors.NewInternalError(err)
	}

	var created Permission
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		var err error
		created, err = s.repo.Create(txCtx, Permission{
			BaseModel:   utils.BaseModel{ID: id},
			Key:         req.Key,
			Description: req.Description,
		})
		if err != nil {
			if errors.Is(err, ErrKeyExists) {
				return apperrors.NewConflictError("a permission with this key already exists")
			}
			return apperrors.NewInternalError(err)
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionPermissionsCreate,
			Resource:   audit.ResourcePermission,
			ResourceID: &created.ID,
			Status:     audit.StatusSuccess,
			Metadata:   map[string]any{"key": created.Key},
		})
	})
	if err != nil {
		return PermissionResponse{}, err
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

	meta := map[string]any{}
	if req.Key != nil {
		meta["key"] = *req.Key
	}
	if req.Description != nil {
		meta["description"] = *req.Description
	}

	var updated Permission
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		var err error
		updated, err = s.repo.Update(txCtx, uid, UpdateParams{
			Key:         req.Key,
			Description: req.Description,
		})
		if err != nil {
			switch {
			case errors.Is(err, ErrNotFound):
				return apperrors.NewNotFoundError("permission not found")
			case errors.Is(err, ErrKeyExists):
				return apperrors.NewConflictError("a permission with this key already exists")
			default:
				return apperrors.NewInternalError(err)
			}
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionPermissionsUpdate,
			Resource:   audit.ResourcePermission,
			ResourceID: &uid,
			Status:     audit.StatusSuccess,
			Metadata:   meta,
		})
	})
	if err != nil {
		return PermissionResponse{}, err
	}

	return ToPermissionResponse(updated), nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return apperrors.NewNotFoundError("permission not found")
	}

	return s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.repo.SoftDelete(txCtx, uid); err != nil {
			if errors.Is(err, ErrNotFound) {
				return apperrors.NewNotFoundError("permission not found")
			}
			return apperrors.NewInternalError(err)
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionPermissionsDelete,
			Resource:   audit.ResourcePermission,
			ResourceID: &uid,
			Status:     audit.StatusSuccess,
		})
	})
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
