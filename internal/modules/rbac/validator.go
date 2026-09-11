package rbac

import "github.com/yourorg/my-golang/pkg/validator"

// ValidateCreateRoleRequest validates a CreateRoleRequest.
func ValidateCreateRoleRequest(req CreateRoleRequest) error {
	return validator.Struct(req)
}

// ValidateUpdateRoleRequest validates an UpdateRoleRequest.
func ValidateUpdateRoleRequest(req UpdateRoleRequest) error {
	return validator.Struct(req)
}

// ValidateCreatePermissionRequest validates a CreatePermissionRequest.
func ValidateCreatePermissionRequest(req CreatePermissionRequest) error {
	return validator.Struct(req)
}

// ValidateUpdatePermissionRequest validates an UpdatePermissionRequest.
func ValidateUpdatePermissionRequest(req UpdatePermissionRequest) error {
	return validator.Struct(req)
}

// ValidateAssignRoleRequest validates an AssignRoleRequest.
func ValidateAssignRoleRequest(req AssignRoleRequest) error {
	return validator.Struct(req)
}

// ValidateAssignPermissionRequest validates an AssignPermissionRequest.
func ValidateAssignPermissionRequest(req AssignPermissionRequest) error {
	return validator.Struct(req)
}
