package rolepermission

import (
	"github.com/gin-gonic/gin"

	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/response"
)

// Handler serves HTTP requests for role-permission assignments.
type Handler struct {
	service Service
}

// NewHandler creates a new role-permission Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// Assign godoc
//
//	@Summary		Assign permission to role
//	@Description	Assigns a permission to a role.
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string					true	"Role ID"
//	@Param			request	body		AssignPermissionRequest	true	"Permission assignment"
//	@Success		200		{object}	response.Envelope
//	@Failure		400		{object}	response.Envelope
//	@Failure		403		{object}	response.Envelope
//	@Failure		404		{object}	response.Envelope
//	@Failure		409		{object}	response.Envelope
//	@Router			/roles/{id}/permissions [post]
func (h *Handler) Assign(c *gin.Context) {
	var req AssignPermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateAssignPermissionRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	if err := h.service.Assign(c.Request.Context(), c.Param("id"), req); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "permission assigned successfully")
}

// Revoke godoc
//
//	@Summary		Revoke permission from role
//	@Description	Revokes a permission assignment from a role.
//	@Tags			roles
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id				path		string	true	"Role ID"
//	@Param			permissionId	path		string	true	"Permission ID"
//	@Success		200				{object}	response.Envelope
//	@Failure		403				{object}	response.Envelope
//	@Failure		404				{object}	response.Envelope
//	@Router			/roles/{id}/permissions/{permissionId} [delete]
func (h *Handler) Revoke(c *gin.Context) {
	if err := h.service.Revoke(c.Request.Context(), c.Param("id"), c.Param("permissionId")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "permission revoked successfully")
}
