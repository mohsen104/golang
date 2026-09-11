// Package user implements the User feature: profile management CRUD,
// listing with pagination/filtering/sorting/search, on top of SQLC-generated
// database access.
package user

import "github.com/yourorg/my-golang/internal/platform/utils"

// User is the domain entity for a user account.
type User struct {
	utils.BaseModel
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
}
