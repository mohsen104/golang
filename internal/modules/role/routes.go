package role

import "github.com/gin-gonic/gin"

// PermissionGuard builds middleware that requires a specific permission key.
type PermissionGuard func(permission string) gin.HandlerFunc

// RegisterRoutes mounts role CRUD endpoints on the given router group.
// All routes require authentication and the matching permission.
func RegisterRoutes(router gin.IRouter, h *Handler, authMiddleware, auditMeta gin.HandlerFunc, require PermissionGuard) {
	roles := router.Group("/roles")
	roles.Use(authMiddleware, auditMeta)
	roles.GET("", require("roles.read"), h.List)
	roles.POST("", require("roles.create"), h.Create)
	roles.GET("/:id", require("roles.read"), h.Get)
	roles.PATCH("/:id", require("roles.update"), h.Update)
	roles.DELETE("/:id", require("roles.delete"), h.Delete)
}
