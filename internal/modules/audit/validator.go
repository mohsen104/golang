package audit

import (
	"strings"
	"time"

	"github.com/google/uuid"

	apperrors "github.com/yourorg/my-golang/pkg/errors"
)

// ValidateListAuditLogsRequest validates optional filter fields.
func ValidateListAuditLogsRequest(req ListAuditLogsRequest) error {
	if req.ActorID != "" {
		if _, err := uuid.Parse(req.ActorID); err != nil {
			return apperrors.NewBadRequestError("invalid actor_id")
		}
	}
	if req.ResourceID != "" {
		if _, err := uuid.Parse(req.ResourceID); err != nil {
			return apperrors.NewBadRequestError("invalid resource_id")
		}
	}
	if req.Status != "" {
		status := strings.ToLower(strings.TrimSpace(req.Status))
		if status != StatusSuccess && status != StatusFailure {
			return apperrors.NewBadRequestError("invalid status")
		}
	}
	if req.From != "" {
		if _, err := time.Parse(time.RFC3339, req.From); err != nil {
			return apperrors.NewBadRequestError("invalid from timestamp; use RFC3339")
		}
	}
	if req.To != "" {
		if _, err := time.Parse(time.RFC3339, req.To); err != nil {
			return apperrors.NewBadRequestError("invalid to timestamp; use RFC3339")
		}
	}
	return nil
}
