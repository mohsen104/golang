// Package province implements CRUD for administrative provinces.
package province

import "github.com/yourorg/my-golang/internal/platform/utils"

// Province is the domain entity for an administrative province.
type Province struct {
	utils.BaseModel
	Title string `json:"title"`
	Code  string `json:"code"`
}
