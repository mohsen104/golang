package user

import "github.com/yourorg/my-golang/pkg/validator"

// ValidateCreateUserRequest validates a CreateUserRequest.
func ValidateCreateUserRequest(req CreateUserRequest) error {
	return validator.Struct(req)
}

// ValidateUpdateUserRequest validates an UpdateUserRequest.
func ValidateUpdateUserRequest(req UpdateUserRequest) error {
	return validator.Struct(req)
}
