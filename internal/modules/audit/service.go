package audit

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/yourorg/my-golang/internal/platform/utils"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/pagination"
)

// Recorder is the write-side abstraction used by other modules.
type Recorder interface {
	Record(ctx context.Context, e Entry) error
}

// Service defines audit use cases (write + read).
type Service interface {
	Recorder
	Get(ctx context.Context, id string) (AuditLogResponse, error)
	List(ctx context.Context, req ListAuditLogsRequest) (AuditLogListResponse, error)
}

type service struct {
	repo Repository
}

// NewService creates a new audit Service.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Record(ctx context.Context, e Entry) error {
	if strings.TrimSpace(e.Action) == "" {
		return apperrors.NewInternalError(errors.New("audit: action is required"))
	}
	if strings.TrimSpace(e.Resource) == "" {
		return apperrors.NewInternalError(errors.New("audit: resource is required"))
	}
	status := e.Status
	if status == "" {
		status = StatusSuccess
	}
	if status != StatusSuccess && status != StatusFailure {
		return apperrors.NewInternalError(errors.New("audit: invalid status"))
	}

	meta := RequestMetaFrom(ctx)
	actorID := e.ActorID
	if actorID == nil {
		actorID = meta.ActorID
	}

	metadata, err := SanitizeMetadata(e.Metadata)
	if err != nil {
		return apperrors.NewInternalError(err)
	}

	id, err := utils.NewUUIDv7()
	if err != nil {
		return apperrors.NewInternalError(err)
	}

	_, err = s.repo.Create(ctx, Log{
		ID:         id,
		ActorID:    actorID,
		Action:     e.Action,
		Resource:   e.Resource,
		ResourceID: e.ResourceID,
		Status:     status,
		IPAddress:  optionalString(meta.IPAddress),
		UserAgent:  optionalString(meta.UserAgent),
		RequestID:  optionalString(meta.RequestID),
		Metadata:   metadata,
	})
	if err != nil {
		return apperrors.NewInternalError(err)
	}
	return nil
}

func (s *service) Get(ctx context.Context, id string) (AuditLogResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return AuditLogResponse{}, apperrors.NewNotFoundError("audit log not found")
	}

	log, err := s.repo.GetByID(ctx, uid)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return AuditLogResponse{}, apperrors.NewNotFoundError("audit log not found")
		}
		return AuditLogResponse{}, apperrors.NewInternalError(err)
	}

	return ToAuditLogResponse(log), nil
}

func (s *service) List(ctx context.Context, req ListAuditLogsRequest) (AuditLogListResponse, error) {
	r := req.Request
	r.Normalize()
	r.SortBy = pagination.AllowedSortColumn(r.SortBy, AllowedSortColumns, DefaultSortColumn)

	filters, err := buildListFilters(req)
	if err != nil {
		return AuditLogListResponse{}, err
	}

	logs, total, err := s.repo.List(ctx, r, filters)
	if err != nil {
		return AuditLogListResponse{}, apperrors.NewInternalError(err)
	}

	return pagination.NewResult(ToAuditLogResponseList(logs), r, total), nil
}

func buildListFilters(req ListAuditLogsRequest) (ListFilters, error) {
	var filters ListFilters

	if req.ActorID != "" {
		id, err := uuid.Parse(req.ActorID)
		if err != nil {
			return ListFilters{}, apperrors.NewBadRequestError("invalid actor_id")
		}
		filters.ActorID = &id
	}
	if req.Action != "" {
		action := req.Action
		filters.Action = &action
	}
	if req.Resource != "" {
		resource := req.Resource
		filters.Resource = &resource
	}
	if req.ResourceID != "" {
		id, err := uuid.Parse(req.ResourceID)
		if err != nil {
			return ListFilters{}, apperrors.NewBadRequestError("invalid resource_id")
		}
		filters.ResourceID = &id
	}
	if req.Status != "" {
		status := strings.ToLower(strings.TrimSpace(req.Status))
		filters.Status = &status
	}
	if req.From != "" {
		t, err := time.Parse(time.RFC3339, req.From)
		if err != nil {
			return ListFilters{}, apperrors.NewBadRequestError("invalid from timestamp; use RFC3339")
		}
		filters.From = &t
	}
	if req.To != "" {
		t, err := time.Parse(time.RFC3339, req.To)
		if err != nil {
			return ListFilters{}, apperrors.NewBadRequestError("invalid to timestamp; use RFC3339")
		}
		filters.To = &t
	}

	return filters, nil
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
