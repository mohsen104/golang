package province

import "github.com/yourorg/my-golang/pkg/validator"

// ValidateCreateProvinceRequest validates a CreateProvinceRequest.
func ValidateCreateProvinceRequest(req CreateProvinceRequest) error {
	return validator.Struct(req)
}

// ValidateUpdateProvinceRequest validates an UpdateProvinceRequest.
func ValidateUpdateProvinceRequest(req UpdateProvinceRequest) error {
	return validator.Struct(req)
}
