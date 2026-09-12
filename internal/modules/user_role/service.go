package userrole

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/yourorg/my-golang/internal/modules/audit"
	"github.com/yourorg/my-golang/internal/modules/role"
	"github.com/yourorg/my-golang/internal/modules/user"
	"github.com/yourorg/my-golang/internal/platform/database"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
)

// Service defines user-role assignment use cases and permission checks.
type Service interface {
	Assign(ctx context.Context, userID string, req AssignRoleRequest) error
	Revoke(ctx context.Context, userID, roleID string) error
	HasPermission(ctx context.Context, userID uuid.UUID, key string) (bool, error)
}

type service struct {
	repo    Repository
	users   user.Repository
	roles   role.Repository
	tx      database.TxManager
	auditor audit.Recorder
}

// NewService creates a new user-role Service.
func NewService(
	repo Repository,
	users user.Repository,
	roles role.Repository,
	tx database.TxManager,
	auditor audit.Recorder,
) Service {
	return &service{repo: repo, users: users, roles: roles, tx: tx, auditor: auditor}
}

func (s *service) Assign(ctx context.Context, userID string, req AssignRoleRequest) error {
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

	if _, err := s.roles.GetByID(ctx, roleID); err != nil {
		if errors.Is(err, role.ErrNotFound) {
			return apperrors.NewNotFoundError("role not found")
		}
		return apperrors.NewInternalError(err)
	}

	return s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.repo.Assign(txCtx, uid, roleID); err != nil {
			if errors.Is(err, ErrAssignmentExists) {
				return apperrors.NewConflictError("role is already assigned to this user")
			}
			return apperrors.NewInternalError(err)
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionUsersAssignRole,
			Resource:   audit.ResourceUser,
			ResourceID: &uid,
			Status:     audit.StatusSuccess,
			Metadata: map[string]any{
				"user_id": uid.String(),
				"role_id": roleID.String(),
			},
		})
	})
}

func (s *service) Revoke(ctx context.Context, userID, roleID string) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return apperrors.NewNotFoundError("user not found")
	}

	rid, err := uuid.Parse(roleID)
	if err != nil {
		return apperrors.NewNotFoundError("role not found")
	}

	return s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.repo.Revoke(txCtx, uid, rid); err != nil {
			if errors.Is(err, ErrAssignmentNotFound) {
				return apperrors.NewNotFoundError("role assignment not found")
			}
			return apperrors.NewInternalError(err)
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionUsersRevokeRole,
			Resource:   audit.ResourceUser,
			ResourceID: &uid,
			Status:     audit.StatusSuccess,
			Metadata: map[string]any{
				"user_id": uid.String(),
				"role_id": rid.String(),
			},
		})
	})
}

func (s *service) HasPermission(ctx context.Context, userID uuid.UUID, key string) (bool, error) {
	has, err := s.repo.UserHasPermission(ctx, userID, key)
	if err != nil {
		return false, apperrors.NewInternalError(err)
	}
	return has, nil
}
