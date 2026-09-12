package userrole

// AssignRoleRequest is the payload for POST /users/:id/roles.
type AssignRoleRequest struct {
	RoleID string `json:"role_id" validate:"required,uuid" example:"018f1000-0000-7000-8000-000000000100"`
} //	@name	AssignRoleRequest
