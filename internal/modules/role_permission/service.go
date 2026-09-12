package rolepermission

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/yourorg/my-golang/internal/modules/audit"
	"github.com/yourorg/my-golang/internal/modules/permission"
	"github.com/yourorg/my-golang/internal/modules/role"
	"github.com/yourorg/my-golang/internal/platform/database"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
)

// Service defines role-permission assignment use cases.
type Service interface {
	Assign(ctx context.Context, roleID string, req AssignPermissionRequest) error
	Revoke(ctx context.Context, roleID, permissionID string) error
}

type service struct {
	repo        Repository
	roles       role.Repository
	permissions permission.Repository
	tx          database.TxManager
	auditor     audit.Recorder
}

// NewService creates a new role-permission Service.
func NewService(
	repo Repository,
	roles role.Repository,
	permissions permission.Repository,
	tx database.TxManager,
	auditor audit.Recorder,
) Service {
	return &service{
		repo:        repo,
		roles:       roles,
		permissions: permissions,
		tx:          tx,
		auditor:     auditor,
	}
}

func (s *service) Assign(ctx context.Context, roleID string, req AssignPermissionRequest) error {
	rid, err := uuid.Parse(roleID)
	if err != nil {
		return apperrors.NewNotFoundError("role not found")
	}

	pid, err := uuid.Parse(req.PermissionID)
	if err != nil {
		return apperrors.NewNotFoundError("permission not found")
	}

	if _, err := s.roles.GetByID(ctx, rid); err != nil {
		if errors.Is(err, role.ErrNotFound) {
			return apperrors.NewNotFoundError("role not found")
		}
		return apperrors.NewInternalError(err)
	}

	if _, err := s.permissions.GetByID(ctx, pid); err != nil {
		if errors.Is(err, permission.ErrNotFound) {
			return apperrors.NewNotFoundError("permission not found")
		}
		return apperrors.NewInternalError(err)
	}

	return s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.repo.Assign(txCtx, rid, pid); err != nil {
			if errors.Is(err, ErrAssignmentExists) {
				return apperrors.NewConflictError("permission is already assigned to this role")
			}
			return apperrors.NewInternalError(err)
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionRolesAssignPerm,
			Resource:   audit.ResourceRole,
			ResourceID: &rid,
			Status:     audit.StatusSuccess,
			Metadata: map[string]any{
				"role_id":       rid.String(),
				"permission_id": pid.String(),
			},
		})
	})
}

func (s *service) Revoke(ctx context.Context, roleID, permissionID string) error {
	rid, err := uuid.Parse(roleID)
	if err != nil {
		return apperrors.NewNotFoundError("role not found")
	}

	pid, err := uuid.Parse(permissionID)
	if err != nil {
		return apperrors.NewNotFoundError("permission not found")
	}

	return s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.repo.Revoke(txCtx, rid, pid); err != nil {
			if errors.Is(err, ErrAssignmentNotFound) {
				return apperrors.NewNotFoundError("permission assignment not found")
			}
			return apperrors.NewInternalError(err)
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionRolesRevokePerm,
			Resource:   audit.ResourceRole,
			ResourceID: &rid,
			Status:     audit.StatusSuccess,
			Metadata: map[string]any{
				"role_id":       rid.String(),
				"permission_id": pid.String(),
			},
		})
	})
}
