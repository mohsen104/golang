package userrole

import "github.com/gin-gonic/gin"

// PermissionGuard builds middleware that requires a specific permission key.
type PermissionGuard func(permission string) gin.HandlerFunc

// RegisterRoutes mounts user-role assignment endpoints.
// All routes require authentication and the matching permission.
func RegisterRoutes(router gin.IRouter, h *Handler, authMiddleware, auditMeta gin.HandlerFunc, require PermissionGuard) {
	users := router.Group("/users")
	users.Use(authMiddleware, auditMeta)
	users.POST("/:id/roles", require("users.assign_role"), h.Assign)
	users.DELETE("/:id/roles/:roleId", require("users.revoke_role"), h.Revoke)
}
