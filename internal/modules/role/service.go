package role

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

// Service defines the role use cases.
type Service interface {
	Create(ctx context.Context, req CreateRoleRequest) (RoleResponse, error)
	Get(ctx context.Context, id string) (RoleResponse, error)
	Update(ctx context.Context, id string, req UpdateRoleRequest) (RoleResponse, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, req ListRolesRequest) (RoleListResponse, error)
}

type service struct {
	repo    Repository
	tx      database.TxManager
	auditor audit.Recorder
}

// NewService creates a new role Service.
func NewService(repo Repository, tx database.TxManager, auditor audit.Recorder) Service {
	return &service{repo: repo, tx: tx, auditor: auditor}
}

func (s *service) Create(ctx context.Context, req CreateRoleRequest) (RoleResponse, error) {
	if err := s.ensureNameAvailable(ctx, req.Name, nil); err != nil {
		return RoleResponse{}, err
	}

	id, err := utils.NewUUIDv7()
	if err != nil {
		return RoleResponse{}, apperrors.NewInternalError(err)
	}

	var created Role
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		var err error
		created, err = s.repo.Create(txCtx, Role{
			BaseModel:   utils.BaseModel{ID: id},
			Name:        req.Name,
			Description: req.Description,
		})
		if err != nil {
			if errors.Is(err, ErrNameExists) {
				return apperrors.NewConflictError("a role with this name already exists")
			}
			return apperrors.NewInternalError(err)
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionRolesCreate,
			Resource:   audit.ResourceRole,
			ResourceID: &created.ID,
			Status:     audit.StatusSuccess,
			Metadata:   map[string]any{"name": created.Name},
		})
	})
	if err != nil {
		return RoleResponse{}, err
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

	meta := map[string]any{}
	if req.Name != nil {
		meta["name"] = *req.Name
	}
	if req.Description != nil {
		meta["description"] = *req.Description
	}

	var updated Role
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		var err error
		updated, err = s.repo.Update(txCtx, uid, UpdateParams{
			Name:        req.Name,
			Description: req.Description,
		})
		if err != nil {
			switch {
			case errors.Is(err, ErrNotFound):
				return apperrors.NewNotFoundError("role not found")
			case errors.Is(err, ErrNameExists):
				return apperrors.NewConflictError("a role with this name already exists")
			default:
				return apperrors.NewInternalError(err)
			}
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionRolesUpdate,
			Resource:   audit.ResourceRole,
			ResourceID: &uid,
			Status:     audit.StatusSuccess,
			Metadata:   meta,
		})
	})
	if err != nil {
		return RoleResponse{}, err
	}

	return ToRoleResponse(updated), nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return apperrors.NewNotFoundError("role not found")
	}

	return s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.repo.SoftDelete(txCtx, uid); err != nil {
			if errors.Is(err, ErrNotFound) {
				return apperrors.NewNotFoundError("role not found")
			}
			return apperrors.NewInternalError(err)
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionRolesDelete,
			Resource:   audit.ResourceRole,
			ResourceID: &uid,
			Status:     audit.StatusSuccess,
		})
	})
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
