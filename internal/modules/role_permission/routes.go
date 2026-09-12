package rolepermission

import "github.com/gin-gonic/gin"

// PermissionGuard builds middleware that requires a specific permission key.
type PermissionGuard func(permission string) gin.HandlerFunc

// RegisterRoutes mounts role-permission assignment endpoints.
// All routes require authentication and the matching permission.
func RegisterRoutes(router gin.IRouter, h *Handler, authMiddleware, auditMeta gin.HandlerFunc, require PermissionGuard) {
	roles := router.Group("/roles")
	roles.Use(authMiddleware, auditMeta)
	roles.POST("/:id/permissions", require("roles.assign_permission"), h.Assign)
	roles.DELETE("/:id/permissions/:permissionId", require("roles.revoke_permission"), h.Revoke)
}
