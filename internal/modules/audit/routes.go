package audit

import "github.com/gin-gonic/gin"

// PermissionGuard builds middleware that requires a specific permission key.
type PermissionGuard func(permission string) gin.HandlerFunc

// RegisterRoutes mounts audit log read endpoints on the given router group.
// All routes require authentication and audit_logs.read.
func RegisterRoutes(
	router gin.IRouter,
	h *Handler,
	authMiddleware gin.HandlerFunc,
	auditMeta gin.HandlerFunc,
	require PermissionGuard,
) {
	logs := router.Group("/audit-logs")
	logs.Use(authMiddleware, auditMeta)
	logs.GET("", require("audit_logs.read"), h.List)
	logs.GET("/:id", require("audit_logs.read"), h.Get)
}
