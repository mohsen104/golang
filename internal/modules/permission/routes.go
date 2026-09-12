package permission

import "github.com/gin-gonic/gin"

// PermissionGuard builds middleware that requires a specific permission key.
type PermissionGuard func(permission string) gin.HandlerFunc

// RegisterRoutes mounts permission CRUD endpoints on the given router group.
// All routes require authentication and the matching permission.
func RegisterRoutes(router gin.IRouter, h *Handler, authMiddleware, auditMeta gin.HandlerFunc, require PermissionGuard) {
	permissions := router.Group("/permissions")
	permissions.Use(authMiddleware, auditMeta)
	permissions.GET("", require("permissions.read"), h.List)
	permissions.POST("", require("permissions.create"), h.Create)
	permissions.GET("/:id", require("permissions.read"), h.Get)
	permissions.PATCH("/:id", require("permissions.update"), h.Update)
	permissions.DELETE("/:id", require("permissions.delete"), h.Delete)
}
