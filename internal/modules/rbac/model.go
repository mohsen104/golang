// Package rbac implements role-based access control: roles, permissions,
// and their assignments to users and roles.
package rbac

import "github.com/yourorg/my-golang/internal/platform/utils"

// Role is the domain entity for a named role.
type Role struct {
	utils.BaseModel
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

// Permission is the domain entity for a permission key.
type Permission struct {
	utils.BaseModel
	Key         string  `json:"key"`
	Description *string `json:"description,omitempty"`
}
