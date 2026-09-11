package rbac

import (
	"github.com/gin-gonic/gin"

	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/response"
)

// Handler serves HTTP requests for the RBAC feature.
type Handler struct {
	service Service
}

// NewHandler creates a new RBAC Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// CreateRole godoc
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
func (h *Handler) CreateRole(c *gin.Context) {
	var req CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateCreateRoleRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	role, err := h.service.CreateRole(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "role created successfully", role)
}

// GetRole godoc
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
func (h *Handler) GetRole(c *gin.Context) {
	role, err := h.service.GetRole(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "role retrieved successfully", role)
}

// UpdateRole godoc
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
func (h *Handler) UpdateRole(c *gin.Context) {
	var req UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateUpdateRoleRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	role, err := h.service.UpdateRole(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "role updated successfully", role)
}

// DeleteRole godoc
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
func (h *Handler) DeleteRole(c *gin.Context) {
	if err := h.service.DeleteRole(c.Request.Context(), c.Param("id")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "role deleted successfully")
}

// ListRoles godoc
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
func (h *Handler) ListRoles(c *gin.Context) {
	var req ListRolesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid query parameters"))
		return
	}

	result, err := h.service.ListRoles(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "roles retrieved successfully", result)
}

// CreatePermission godoc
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
func (h *Handler) CreatePermission(c *gin.Context) {
	var req CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateCreatePermissionRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	permission, err := h.service.CreatePermission(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "permission created successfully", permission)
}

// GetPermission godoc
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
func (h *Handler) GetPermission(c *gin.Context) {
	permission, err := h.service.GetPermission(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "permission retrieved successfully", permission)
}

// UpdatePermission godoc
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
func (h *Handler) UpdatePermission(c *gin.Context) {
	var req UpdatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateUpdatePermissionRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	permission, err := h.service.UpdatePermission(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "permission updated successfully", permission)
}

// DeletePermission godoc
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
func (h *Handler) DeletePermission(c *gin.Context) {
	if err := h.service.DeletePermission(c.Request.Context(), c.Param("id")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "permission deleted successfully")
}

// ListPermissions godoc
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
func (h *Handler) ListPermissions(c *gin.Context) {
	var req ListPermissionsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid query parameters"))
		return
	}

	result, err := h.service.ListPermissions(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "permissions retrieved successfully", result)
}

// AssignUserRole godoc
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
func (h *Handler) AssignUserRole(c *gin.Context) {
	var req AssignRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateAssignRoleRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	if err := h.service.AssignUserRole(c.Request.Context(), c.Param("id"), req); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "role assigned successfully")
}

// RevokeUserRole godoc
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
func (h *Handler) RevokeUserRole(c *gin.Context) {
	if err := h.service.RevokeUserRole(c.Request.Context(), c.Param("id"), c.Param("roleId")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "role revoked successfully")
}

// AssignRolePermission godoc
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
func (h *Handler) AssignRolePermission(c *gin.Context) {
	var req AssignPermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateAssignPermissionRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	if err := h.service.AssignRolePermission(c.Request.Context(), c.Param("id"), req); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "permission assigned successfully")
}

// RevokeRolePermission godoc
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
func (h *Handler) RevokeRolePermission(c *gin.Context) {
	if err := h.service.RevokeRolePermission(c.Request.Context(), c.Param("id"), c.Param("permissionId")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "permission revoked successfully")
}
