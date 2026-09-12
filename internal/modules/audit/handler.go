package audit

import (
	"github.com/gin-gonic/gin"

	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/response"
)

// Handler serves HTTP requests for audit logs.
type Handler struct {
	service Service
}

// NewHandler creates a new audit Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// List godoc
//
//	@Summary		List audit logs
//	@Description	Returns a paginated list of audit log entries.
//	@Tags			audit-logs
//	@Produce		json
//	@Security		BearerAuth
//	@Param			page		query		int		false	"Page number"		default(1)
//	@Param			limit		query		int		false	"Items per page"	default(20)
//	@Param			sort_by		query		string	false	"Sort column (created_at)"
//	@Param			sort_dir	query		string	false	"Sort direction (asc, desc)"
//	@Param			actor_id	query		string	false	"Filter by actor user ID"
//	@Param			action		query		string	false	"Filter by action"
//	@Param			resource	query		string	false	"Filter by resource"
//	@Param			resource_id	query		string	false	"Filter by resource ID"
//	@Param			status		query		string	false	"Filter by status (success, failure)"
//	@Param			from		query		string	false	"Created at from (RFC3339)"
//	@Param			to			query		string	false	"Created at to (RFC3339)"
//	@Success		200			{object}	response.Envelope{data=AuditLogListResponse}
//	@Failure		400			{object}	response.Envelope
//	@Failure		403			{object}	response.Envelope
//	@Router			/audit-logs [get]
func (h *Handler) List(c *gin.Context) {
	var req ListAuditLogsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid query parameters"))
		return
	}

	if err := ValidateListAuditLogsRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.service.List(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "audit logs retrieved successfully", result)
}

// Get godoc
//
//	@Summary		Get an audit log
//	@Description	Returns a single audit log entry by ID.
//	@Tags			audit-logs
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"Audit log ID"
//	@Success		200	{object}	response.Envelope{data=AuditLogResponse}
//	@Failure		403	{object}	response.Envelope
//	@Failure		404	{object}	response.Envelope
//	@Router			/audit-logs/{id} [get]
func (h *Handler) Get(c *gin.Context) {
	log, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "audit log retrieved successfully", log)
}
