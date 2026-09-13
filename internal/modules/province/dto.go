package province

import (
	"time"

	"github.com/yourorg/my-golang/pkg/pagination"
)

// CreateProvinceRequest is the payload for POST /provinces.
type CreateProvinceRequest struct {
	Title string `json:"title" validate:"required,min=1,max=100" example:"Tehran"`
	Code  string `json:"code" validate:"required,min=1,max=10" example:"07"`
} //	@name	CreateProvinceRequest

// UpdateProvinceRequest is the payload for PATCH /provinces/:id.
type UpdateProvinceRequest struct {
	Title *string `json:"title" validate:"omitempty,min=1,max=100" example:"Tehran"`
	Code  *string `json:"code" validate:"omitempty,min=1,max=10" example:"07"`
} //	@name	UpdateProvinceRequest

// ListProvincesRequest is the query-parameter payload for GET /provinces.
type ListProvincesRequest struct {
	pagination.Request
} //	@name	ListProvincesRequest

// ProvinceResponse is the public representation of a Province.
type ProvinceResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Code      string    `json:"code"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
} //	@name	ProvinceResponse

// ToProvinceResponse converts a domain Province into its API representation.
func ToProvinceResponse(p Province) ProvinceResponse {
	return ProvinceResponse{
		ID:        p.ID.String(),
		Title:     p.Title,
		Code:      p.Code,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

// ToProvinceResponseList converts a slice of Provinces into API responses.
func ToProvinceResponseList(provinces []Province) []ProvinceResponse {
	out := make([]ProvinceResponse, 0, len(provinces))
	for _, p := range provinces {
		out = append(out, ToProvinceResponse(p))
	}
	return out
}

// ProvinceListResponse is the payload returned by GET /provinces.
type ProvinceListResponse = pagination.Result[ProvinceResponse] //	@name	ProvinceListResponse
