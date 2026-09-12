package rolepermission

import "github.com/yourorg/my-golang/pkg/validator"

// ValidateAssignPermissionRequest validates an AssignPermissionRequest.
func ValidateAssignPermissionRequest(req AssignPermissionRequest) error {
	return validator.Struct(req)
}
