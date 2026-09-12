package permission

import "github.com/yourorg/my-golang/pkg/validator"

// ValidateCreatePermissionRequest validates a CreatePermissionRequest.
func ValidateCreatePermissionRequest(req CreatePermissionRequest) error {
	return validator.Struct(req)
}

// ValidateUpdatePermissionRequest validates an UpdatePermissionRequest.
func ValidateUpdatePermissionRequest(req UpdatePermissionRequest) error {
	return validator.Struct(req)
}
