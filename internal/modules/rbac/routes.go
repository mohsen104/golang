package rbac

import "github.com/gin-gonic/gin"

// PermissionGuard builds middleware that requires a specific permission key.
type PermissionGuard func(permission string) gin.HandlerFunc

// RegisterRoutes mounts RBAC endpoints on the given router group.
// All routes require authentication and the matching permission.
func RegisterRoutes(router gin.IRouter, h *Handler, authMiddleware gin.HandlerFunc, require PermissionGuard) {
	roles := router.Group("/roles")
	roles.Use(authMiddleware)
	roles.GET("", require("roles.read"), h.ListRoles)
	roles.POST("", require("roles.create"), h.CreateRole)
	roles.GET("/:id", require("roles.read"), h.GetRole)
	roles.PATCH("/:id", require("roles.update"), h.UpdateRole)
	roles.DELETE("/:id", require("roles.delete"), h.DeleteRole)
	roles.POST("/:id/permissions", require("roles.assign_permission"), h.AssignRolePermission)
	roles.DELETE("/:id/permissions/:permissionId", require("roles.revoke_permission"), h.RevokeRolePermission)

	permissions := router.Group("/permissions")
	permissions.Use(authMiddleware)
	permissions.GET("", require("permissions.read"), h.ListPermissions)
	permissions.POST("", require("permissions.create"), h.CreatePermission)
	permissions.GET("/:id", require("permissions.read"), h.GetPermission)
	permissions.PATCH("/:id", require("permissions.update"), h.UpdatePermission)
	permissions.DELETE("/:id", require("permissions.delete"), h.DeletePermission)

	users := router.Group("/users")
	users.Use(authMiddleware)
	users.POST("/:id/roles", require("users.assign_role"), h.AssignUserRole)
	users.DELETE("/:id/roles/:roleId", require("users.revoke_role"), h.RevokeUserRole)
}
