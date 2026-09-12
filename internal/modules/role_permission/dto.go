package rolepermission

// AssignPermissionRequest is the payload for POST /roles/:id/permissions.
type AssignPermissionRequest struct {
	PermissionID string `json:"permission_id" validate:"required,uuid" example:"018f1000-0000-7000-8000-000000000001"`
} //	@name	AssignPermissionRequest
