package user

import "github.com/gin-gonic/gin"

// PermissionGuard builds middleware that requires a specific permission key.
type PermissionGuard func(permission string) gin.HandlerFunc

// RegisterRoutes mounts the user CRUD endpoints on the given router group.
// All routes require a valid access token and the matching permission.
func RegisterRoutes(router gin.IRouter, h *Handler, authMiddleware, auditMeta gin.HandlerFunc, require PermissionGuard) {
	group := router.Group("/users")
	group.Use(authMiddleware, auditMeta)

	group.POST("", require("users.create"), h.Create)
	group.GET("", require("users.read"), h.List)
	group.GET("/:id", require("users.read"), h.Get)
	group.PATCH("/:id", require("users.update"), h.Update)
	group.DELETE("/:id", require("users.delete"), h.Delete)
}
