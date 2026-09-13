package province

import (
	"github.com/gin-gonic/gin"

	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/response"
)

// Handler serves HTTP requests for provinces.
type Handler struct {
	service Service
}

// NewHandler creates a new province Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// Create godoc
//
//	@Summary		Create a province
//	@Description	Creates a new province.
//	@Tags			provinces
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		CreateProvinceRequest	true	"Province payload"
//	@Success		201		{object}	response.Envelope{data=ProvinceResponse}
//	@Failure		400		{object}	response.Envelope
//	@Failure		403		{object}	response.Envelope
//	@Failure		409		{object}	response.Envelope
//	@Router			/provinces [post]
func (h *Handler) Create(c *gin.Context) {
	var req CreateProvinceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateCreateProvinceRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	p, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "province created successfully", p)
}

// Get godoc
//
//	@Summary		Get a province
//	@Description	Returns a single province by ID.
//	@Tags			provinces
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"Province ID"
//	@Success		200	{object}	response.Envelope{data=ProvinceResponse}
//	@Failure		403	{object}	response.Envelope
//	@Failure		404	{object}	response.Envelope
//	@Router			/provinces/{id} [get]
func (h *Handler) Get(c *gin.Context) {
	p, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "province retrieved successfully", p)
}

// Update godoc
//
//	@Summary		Update a province
//	@Description	Partially updates a province.
//	@Tags			provinces
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string					true	"Province ID"
//	@Param			request	body		UpdateProvinceRequest	true	"Fields to update"
//	@Success		200		{object}	response.Envelope{data=ProvinceResponse}
//	@Failure		400		{object}	response.Envelope
//	@Failure		403		{object}	response.Envelope
//	@Failure		404		{object}	response.Envelope
//	@Failure		409		{object}	response.Envelope
//	@Router			/provinces/{id} [patch]
func (h *Handler) Update(c *gin.Context) {
	var req UpdateProvinceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateUpdateProvinceRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	p, err := h.service.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "province updated successfully", p)
}

// Delete godoc
//
//	@Summary		Delete a province
//	@Description	Soft-deletes a province by ID.
//	@Tags			provinces
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"Province ID"
//	@Success		200	{object}	response.Envelope
//	@Failure		403	{object}	response.Envelope
//	@Failure		404	{object}	response.Envelope
//	@Router			/provinces/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "province deleted successfully")
}

// List godoc
//
//	@Summary		List provinces
//	@Description	Returns a paginated list of provinces.
//	@Tags			provinces
//	@Produce		json
//	@Security		BearerAuth
//	@Param			page		query		int		false	"Page number"		default(1)
//	@Param			limit		query		int		false	"Items per page"	default(20)
//	@Param			search		query		string	false	"Search term"
//	@Param			sort_by		query		string	false	"Sort column (title, code, created_at)"
//	@Param			sort_dir	query		string	false	"Sort direction (asc, desc)"
//	@Success		200			{object}	response.Envelope{data=ProvinceListResponse}
//	@Failure		403			{object}	response.Envelope
//	@Router			/provinces [get]
func (h *Handler) List(c *gin.Context) {
	var req ListProvincesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid query parameters"))
		return
	}

	result, err := h.service.List(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "provinces retrieved successfully", result)
}
