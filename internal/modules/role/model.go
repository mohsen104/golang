// Package role implements CRUD for named roles.
package role

import "github.com/yourorg/my-golang/internal/platform/utils"

// Role is the domain entity for a named role.
type Role struct {
	utils.BaseModel
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}
