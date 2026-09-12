package role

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
