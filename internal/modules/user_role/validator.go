package userrole

import "github.com/yourorg/my-golang/pkg/validator"

// ValidateAssignRoleRequest validates an AssignRoleRequest.
func ValidateAssignRoleRequest(req AssignRoleRequest) error {
	return validator.Struct(req)
}
