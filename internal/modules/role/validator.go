package role

import "github.com/yourorg/my-golang/pkg/validator"

// ValidateCreateRoleRequest validates a CreateRoleRequest.
func ValidateCreateRoleRequest(req CreateRoleRequest) error {
	return validator.Struct(req)
}

// ValidateUpdateRoleRequest validates an UpdateRoleRequest.
func ValidateUpdateRoleRequest(req UpdateRoleRequest) error {
	return validator.Struct(req)
}
