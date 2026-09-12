package permission

import (
	"time"

	"github.com/yourorg/my-golang/pkg/pagination"
)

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
