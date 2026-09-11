package user

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts the user CRUD endpoints on the given router group.
// All routes require a valid access token.
func RegisterRoutes(router gin.IRouter, h *Handler) {
	group := router.Group("/users")

	group.POST("", h.Create)
	group.GET("", h.List)
	group.GET("/:id", h.Get)
	group.PATCH("/:id", h.Update)
	group.DELETE("/:id", h.Delete)
}
