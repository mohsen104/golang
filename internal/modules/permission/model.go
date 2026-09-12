// Package permission implements CRUD for permission keys.
package permission

import "github.com/yourorg/my-golang/internal/platform/utils"

// Permission is the domain entity for a permission key.
type Permission struct {
	utils.BaseModel
	Key         string  `json:"key"`
	Description *string `json:"description,omitempty"`
}
