package role

import (
	"github.com/gin-gonic/gin"

	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/response"
)

// Handler serves HTTP requests for roles.
type Handler struct {
	service Service
}

// NewHandler creates a new role Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// Create godoc
//
//	@Summary		Create a role
//	@Description	Creates a new role.
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		CreateRoleRequest	true	"Role payload"
//	@Success		201		{object}	response.Envelope{data=RoleResponse}
//	@Failure		400		{object}	response.Envelope
//	@Failure		403		{object}	response.Envelope
//	@Failure		409		{object}	response.Envelope
//	@Router			/roles [post]
func (h *Handler) Create(c *gin.Context) {
	var req CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateCreateRoleRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	role, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "role created successfully", role)
}

// Get godoc
//
//	@Summary		Get a role
//	@Description	Returns a single role by ID.
//	@Tags			roles
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"Role ID"
//	@Success		200	{object}	response.Envelope{data=RoleResponse}
//	@Failure		403	{object}	response.Envelope
//	@Failure		404	{object}	response.Envelope
//	@Router			/roles/{id} [get]
func (h *Handler) Get(c *gin.Context) {
	role, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "role retrieved successfully", role)
}

// Update godoc
//
//	@Summary		Update a role
//	@Description	Partially updates a role.
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string				true	"Role ID"
//	@Param			request	body		UpdateRoleRequest	true	"Fields to update"
//	@Success		200		{object}	response.Envelope{data=RoleResponse}
//	@Failure		400		{object}	response.Envelope
//	@Failure		403		{object}	response.Envelope
//	@Failure		404		{object}	response.Envelope
//	@Failure		409		{object}	response.Envelope
//	@Router			/roles/{id} [patch]
func (h *Handler) Update(c *gin.Context) {
	var req UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateUpdateRoleRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	role, err := h.service.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "role updated successfully", role)
}

// Delete godoc
//
//	@Summary		Delete a role
//	@Description	Soft-deletes a role by ID.
//	@Tags			roles
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"Role ID"
//	@Success		200	{object}	response.Envelope
//	@Failure		403	{object}	response.Envelope
//	@Failure		404	{object}	response.Envelope
//	@Router			/roles/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "role deleted successfully")
}

// List godoc
//
//	@Summary		List roles
//	@Description	Returns a paginated list of roles.
//	@Tags			roles
//	@Produce		json
//	@Security		BearerAuth
//	@Param			page		query		int		false	"Page number"		default(1)
//	@Param			limit		query		int		false	"Items per page"	default(20)
//	@Param			search		query		string	false	"Search term"
//	@Param			sort_by		query		string	false	"Sort column (name, created_at)"
//	@Param			sort_dir	query		string	false	"Sort direction (asc, desc)"
//	@Success		200			{object}	response.Envelope{data=RoleListResponse}
//	@Failure		403			{object}	response.Envelope
//	@Router			/roles [get]
func (h *Handler) List(c *gin.Context) {
	var req ListRolesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid query parameters"))
		return
	}

	result, err := h.service.List(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "roles retrieved successfully", result)
}
