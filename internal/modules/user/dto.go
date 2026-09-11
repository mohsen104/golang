package user

import (
	"time"

	"github.com/yourorg/my-golang/pkg/pagination"
)

// CreateUserRequest is the payload for POST /users.
type CreateUserRequest struct {
	Email    string `json:"email" validate:"required,email" example:"jane.doe@example.com"`
	Password string `json:"password" validate:"required,min=8,max=72" example:"Str0ngP@ssword!"`
} //	@name	CreateUserRequest

// UpdateUserRequest is the payload for PATCH /users/:id. All fields are
// optional to support partial updates.
type UpdateUserRequest struct {
	Email    *string `json:"email" validate:"omitempty,email" example:"jane.doe@example.com"`
	Password *string `json:"password" validate:"omitempty,min=8,max=72" example:"NewStr0ngP@ssword!"`
} //	@name	UpdateUserRequest

// ListUsersRequest is the query-parameter payload for GET /users.
type ListUsersRequest struct {
	pagination.Request
} //	@name	ListUsersRequest

// Response is the safe, public representation of a User — it never
// includes the password hash.
type Response struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
} //	@name	UserResponse

// ToResponse converts a domain User into its safe API representation.
func ToResponse(u User) Response {
	return Response{
		ID:        u.ID.String(),
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// ToResponseList converts a slice of domain Users into their safe API
// representation.
func ToResponseList(users []User) []Response {
	responses := make([]Response, 0, len(users))
	for _, u := range users {
		responses = append(responses, ToResponse(u))
	}
	return responses
}

// ListResponse is the payload returned by GET /users.
type ListResponse = pagination.Result[Response] //	@name	ListUsersResponse
