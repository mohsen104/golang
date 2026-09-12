package userrole

import (
	"github.com/gin-gonic/gin"

	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/response"
)

// Handler serves HTTP requests for user-role assignments.
type Handler struct {
	service Service
}

// NewHandler creates a new user-role Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// Assign godoc
//
//	@Summary		Assign role to user
//	@Description	Assigns a role to a user.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string				true	"User ID"
//	@Param			request	body		AssignRoleRequest	true	"Role assignment"
//	@Success		200		{object}	response.Envelope
//	@Failure		400		{object}	response.Envelope
//	@Failure		403		{object}	response.Envelope
//	@Failure		404		{object}	response.Envelope
//	@Failure		409		{object}	response.Envelope
//	@Router			/users/{id}/roles [post]
func (h *Handler) Assign(c *gin.Context) {
	var req AssignRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateAssignRoleRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	if err := h.service.Assign(c.Request.Context(), c.Param("id"), req); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "role assigned successfully")
}

// Revoke godoc
//
//	@Summary		Revoke role from user
//	@Description	Revokes a role assignment from a user.
//	@Tags			users
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string	true	"User ID"
//	@Param			roleId	path		string	true	"Role ID"
//	@Success		200		{object}	response.Envelope
//	@Failure		403		{object}	response.Envelope
//	@Failure		404		{object}	response.Envelope
//	@Router			/users/{id}/roles/{roleId} [delete]
func (h *Handler) Revoke(c *gin.Context) {
	if err := h.service.Revoke(c.Request.Context(), c.Param("id"), c.Param("roleId")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "role revoked successfully")
}
