package rbac

import (
	"time"

	"github.com/yourorg/my-golang/pkg/pagination"
)

// CreateRoleRequest is the payload for POST /roles.
type CreateRoleRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=100" example:"editor"`
	Description *string `json:"description" validate:"omitempty,max=500" example:"Can edit content"`
} //	@name	CreateRoleRequest

// UpdateRoleRequest is the payload for PATCH /roles/:id.
type UpdateRoleRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=100" example:"editor"`
	Description *string `json:"description" validate:"omitempty,max=500" example:"Can edit content"`
} //	@name	UpdateRoleRequest

// ListRolesRequest is the query-parameter payload for GET /roles.
type ListRolesRequest struct {
	pagination.Request
} //	@name	ListRolesRequest

// RoleResponse is the public representation of a Role.
type RoleResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
} //	@name	RoleResponse

// ToRoleResponse converts a domain Role into its API representation.
func ToRoleResponse(r Role) RoleResponse {
	return RoleResponse{
		ID:          r.ID.String(),
		Name:        r.Name,
		Description: r.Description,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}

// ToRoleResponseList converts a slice of Roles into API responses.
func ToRoleResponseList(roles []Role) []RoleResponse {
	out := make([]RoleResponse, 0, len(roles))
	for _, r := range roles {
		out = append(out, ToRoleResponse(r))
	}
	return out
}

// RoleListResponse is the payload returned by GET /roles.
type RoleListResponse = pagination.Result[RoleResponse] //	@name	RoleListResponse

// CreatePermissionRequest is the payload for POST /permissions.
type CreatePermissionRequest struct {
	Key         string  `json:"key" validate:"required,min=1,max=100" example:"users.read"`
	Description *string `json:"description" validate:"omitempty,max=500" example:"List and view users"`
} //	@name	CreatePermissionRequest

// UpdatePermissionRequest is the payload for PATCH /permissions/:id.
type UpdatePermissionRequest struct {
	Key         *string `json:"key" validate:"omitempty,min=1,max=100" example:"users.read"`
	Description *string `json:"description" validate:"omitempty,max=500" example:"List and view users"`
} //	@name	UpdatePermissionRequest

// ListPermissionsRequest is the query-parameter payload for GET /permissions.
type ListPermissionsRequest struct {
	pagination.Request
} //	@name	ListPermissionsRequest

// PermissionResponse is the public representation of a Permission.
type PermissionResponse struct {
	ID          string    `json:"id"`
	Key         string    `json:"key"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
} //	@name	PermissionResponse

// ToPermissionResponse converts a domain Permission into its API representation.
func ToPermissionResponse(p Permission) PermissionResponse {
	return PermissionResponse{
		ID:          p.ID.String(),
		Key:         p.Key,
		Description: p.Description,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

// ToPermissionResponseList converts a slice of Permissions into API responses.
func ToPermissionResponseList(permissions []Permission) []PermissionResponse {
	out := make([]PermissionResponse, 0, len(permissions))
	for _, p := range permissions {
		out = append(out, ToPermissionResponse(p))
	}
	return out
}

// PermissionListResponse is the payload returned by GET /permissions.
type PermissionListResponse = pagination.Result[PermissionResponse] //	@name	PermissionListResponse

// AssignRoleRequest is the payload for POST /users/:id/roles.
type AssignRoleRequest struct {
	RoleID string `json:"role_id" validate:"required,uuid" example:"018f1000-0000-7000-8000-000000000100"`
} //	@name	AssignRoleRequest

// AssignPermissionRequest is the payload for POST /roles/:id/permissions.
type AssignPermissionRequest struct {
	PermissionID string `json:"permission_id" validate:"required,uuid" example:"018f1000-0000-7000-8000-000000000001"`
} //	@name	AssignPermissionRequest
