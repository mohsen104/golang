package permission

import (
	"github.com/gin-gonic/gin"

	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/response"
)

// Handler serves HTTP requests for permissions.
type Handler struct {
	service Service
}

// NewHandler creates a new permission Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// Create godoc
//
//	@Summary		Create a permission
//	@Description	Creates a new permission.
//	@Tags			permissions
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		CreatePermissionRequest	true	"Permission payload"
//	@Success		201		{object}	response.Envelope{data=PermissionResponse}
//	@Failure		400		{object}	response.Envelope
//	@Failure		403		{object}	response.Envelope
//	@Failure		409		{object}	response.Envelope
//	@Router			/permissions [post]
func (h *Handler) Create(c *gin.Context) {
	var req CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateCreatePermissionRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	permission, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "permission created successfully", permission)
}

// Get godoc
//
//	@Summary		Get a permission
//	@Description	Returns a single permission by ID.
//	@Tags			permissions
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"Permission ID"
//	@Success		200	{object}	response.Envelope{data=PermissionResponse}
//	@Failure		403	{object}	response.Envelope
//	@Failure		404	{object}	response.Envelope
//	@Router			/permissions/{id} [get]
func (h *Handler) Get(c *gin.Context) {
	permission, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "permission retrieved successfully", permission)
}

// Update godoc
//
//	@Summary		Update a permission
//	@Description	Partially updates a permission.
//	@Tags			permissions
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string					true	"Permission ID"
//	@Param			request	body		UpdatePermissionRequest	true	"Fields to update"
//	@Success		200		{object}	response.Envelope{data=PermissionResponse}
//	@Failure		400		{object}	response.Envelope
//	@Failure		403		{object}	response.Envelope
//	@Failure		404		{object}	response.Envelope
//	@Failure		409		{object}	response.Envelope
//	@Router			/permissions/{id} [patch]
func (h *Handler) Update(c *gin.Context) {
	var req UpdatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateUpdatePermissionRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	permission, err := h.service.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "permission updated successfully", permission)
}

// Delete godoc
//
//	@Summary		Delete a permission
//	@Description	Soft-deletes a permission by ID.
//	@Tags			permissions
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"Permission ID"
//	@Success		200	{object}	response.Envelope
//	@Failure		403	{object}	response.Envelope
//	@Failure		404	{object}	response.Envelope
//	@Router			/permissions/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "permission deleted successfully")
}

// List godoc
//
//	@Summary		List permissions
//	@Description	Returns a paginated list of permissions.
//	@Tags			permissions
//	@Produce		json
//	@Security		BearerAuth
//	@Param			page		query		int		false	"Page number"		default(1)
//	@Param			limit		query		int		false	"Items per page"	default(20)
//	@Param			search		query		string	false	"Search term"
//	@Param			sort_by		query		string	false	"Sort column (key, created_at)"
//	@Param			sort_dir	query		string	false	"Sort direction (asc, desc)"
//	@Success		200			{object}	response.Envelope{data=PermissionListResponse}
//	@Failure		403			{object}	response.Envelope
//	@Router			/permissions [get]
func (h *Handler) List(c *gin.Context) {
	var req ListPermissionsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid query parameters"))
		return
	}

	result, err := h.service.List(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "permissions retrieved successfully", result)
}
