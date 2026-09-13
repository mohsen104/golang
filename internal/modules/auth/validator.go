package auth

import "github.com/yourorg/my-golang/pkg/validator"

// ValidateCredentialsRequest validates a CredentialsRequest.
func ValidateCredentialsRequest(req CredentialsRequest) error {
	return validator.Struct(req)
}

// ValidateRefreshRequest validates a RefreshRequest.
func ValidateRefreshRequest(req RefreshRequest) error {
	return validator.Struct(req)
}

// ValidateChangePasswordRequest validates a ChangePasswordRequest.
func ValidateChangePasswordRequest(req ChangePasswordRequest) error {
	return validator.Struct(req)
}
