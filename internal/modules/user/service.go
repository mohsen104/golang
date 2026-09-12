package user

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/yourorg/my-golang/internal/modules/audit"
	"github.com/yourorg/my-golang/internal/platform/database"
	"github.com/yourorg/my-golang/internal/platform/security"
	"github.com/yourorg/my-golang/internal/platform/utils"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/pagination"
)

// Service defines the User use cases.
type Service interface {
	Create(ctx context.Context, req CreateUserRequest) (Response, error)
	GetByID(ctx context.Context, id string) (Response, error)
	Update(ctx context.Context, id string, req UpdateUserRequest) (Response, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, req ListUsersRequest) (ListResponse, error)
}

type service struct {
	repo    Repository
	tx      database.TxManager
	auditor audit.Recorder
}

// NewService creates a new user Service.
func NewService(repo Repository, tx database.TxManager, auditor audit.Recorder) Service {
	return &service{repo: repo, tx: tx, auditor: auditor}
}

func (s *service) Create(ctx context.Context, req CreateUserRequest) (Response, error) {
	if err := s.ensureEmailAvailable(ctx, req.Email, nil); err != nil {
		return Response{}, err
	}

	hash, err := security.HashPassword(req.Password)
	if err != nil {
		return Response{}, apperrors.NewInternalError(err)
	}

	id, err := utils.NewUUIDv7()
	if err != nil {
		return Response{}, apperrors.NewInternalError(err)
	}

	var created User
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		var err error
		created, err = s.repo.Create(txCtx, User{
			BaseModel:    utils.BaseModel{ID: id},
			Email:        req.Email,
			PasswordHash: hash,
		})
		if err != nil {
			if errors.Is(err, ErrEmailAlreadyExists) {
				return apperrors.NewConflictError("an account with this email already exists")
			}
			return apperrors.NewInternalError(err)
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionUsersCreate,
			Resource:   audit.ResourceUser,
			ResourceID: &created.ID,
			Status:     audit.StatusSuccess,
			Metadata:   map[string]any{"email": created.Email},
		})
	})
	if err != nil {
		return Response{}, err
	}

	return ToResponse(created), nil
}

func (s *service) GetByID(ctx context.Context, id string) (Response, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return Response{}, apperrors.NewNotFoundError("user not found")
	}

	u, err := s.repo.GetByID(ctx, uid)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Response{}, apperrors.NewNotFoundError("user not found")
		}
		return Response{}, apperrors.NewInternalError(err)
	}

	return ToResponse(u), nil
}

func (s *service) Update(ctx context.Context, id string, req UpdateUserRequest) (Response, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return Response{}, apperrors.NewNotFoundError("user not found")
	}

	if req.Email != nil {
		if err := s.ensureEmailAvailable(ctx, *req.Email, &uid); err != nil {
			return Response{}, err
		}
	}

	params := UpdateParams{Email: req.Email}
	if req.Password != nil {
		hash, err := security.HashPassword(*req.Password)
		if err != nil {
			return Response{}, apperrors.NewInternalError(err)
		}
		params.PasswordHash = &hash
	}

	meta := map[string]any{}
	if req.Email != nil {
		meta["email"] = *req.Email
	}
	if req.Password != nil {
		meta["password_changed"] = true
	}

	var updated User
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		var err error
		updated, err = s.repo.Update(txCtx, uid, params)
		if err != nil {
			switch {
			case errors.Is(err, ErrNotFound):
				return apperrors.NewNotFoundError("user not found")
			case errors.Is(err, ErrEmailAlreadyExists):
				return apperrors.NewConflictError("an account with this email already exists")
			default:
				return apperrors.NewInternalError(err)
			}
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionUsersUpdate,
			Resource:   audit.ResourceUser,
			ResourceID: &uid,
			Status:     audit.StatusSuccess,
			Metadata:   meta,
		})
	})
	if err != nil {
		return Response{}, err
	}

	return ToResponse(updated), nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return apperrors.NewNotFoundError("user not found")
	}

	return s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.repo.SoftDelete(txCtx, uid); err != nil {
			if errors.Is(err, ErrNotFound) {
				return apperrors.NewNotFoundError("user not found")
			}
			return apperrors.NewInternalError(err)
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionUsersDelete,
			Resource:   audit.ResourceUser,
			ResourceID: &uid,
			Status:     audit.StatusSuccess,
		})
	})
}

func (s *service) List(ctx context.Context, req ListUsersRequest) (ListResponse, error) {
	r := req.Request
	r.Normalize()
	r.SortBy = pagination.AllowedSortColumn(r.SortBy, AllowedSortColumns, DefaultSortColumn)

	users, total, err := s.repo.List(ctx, r)
	if err != nil {
		return ListResponse{}, apperrors.NewInternalError(err)
	}

	return pagination.NewResult(ToResponseList(users), r, total), nil
}

// ensureEmailAvailable returns a ConflictError if email is already used by
// a different user than excludeID (excludeID is nil for creation).
func (s *service) ensureEmailAvailable(ctx context.Context, email string, excludeID *uuid.UUID) error {
	existing, err := s.repo.GetByEmail(ctx, email)
	switch {
	case err == nil:
		if excludeID == nil || existing.ID != *excludeID {
			return apperrors.NewConflictError("an account with this email already exists")
		}
		return nil
	case errors.Is(err, ErrNotFound):
		return nil
	default:
		return apperrors.NewInternalError(err)
	}
}
