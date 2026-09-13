package province

import "github.com/gin-gonic/gin"

// PermissionGuard builds middleware that requires a specific permission key.
type PermissionGuard func(permission string) gin.HandlerFunc

// RegisterRoutes mounts province CRUD endpoints on the given router group.
// All routes require authentication and the matching permission.
func RegisterRoutes(router gin.IRouter, h *Handler, authMiddleware, auditMeta gin.HandlerFunc, require PermissionGuard) {
	provinces := router.Group("/provinces")
	provinces.Use(authMiddleware, auditMeta)
	provinces.GET("", require("provinces.read"), h.List)
	provinces.POST("", require("provinces.create"), h.Create)
	provinces.GET("/:id", require("provinces.read"), h.Get)
	provinces.PATCH("/:id", require("provinces.update"), h.Update)
	provinces.DELETE("/:id", require("provinces.delete"), h.Delete)
}
