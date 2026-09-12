package auth

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts the auth endpoints on the given router group.
// Public auth flows remain unauthenticated; self-service routes require a
// valid access token but are not subject to permission checks.
func RegisterRoutes(router gin.IRouter, h *Handler, authMiddleware, auditMeta gin.HandlerFunc) {
	group := router.Group("/auth")

	group.POST("/register", h.Register)
	group.POST("/login", h.Login)
	group.POST("/refresh", h.Refresh)
	group.POST("/logout", h.Logout)
	group.POST("/forgot-password", h.ForgotPassword)
	group.POST("/reset-password", h.ResetPassword)

	protected := group.Group("")
	protected.Use(authMiddleware, auditMeta)
	protected.POST("/change-password", h.ChangePassword)
	protected.GET("/sessions", h.ListSessions)
	protected.DELETE("/sessions/:id", h.RevokeSession)
	protected.GET("/me", h.Me)
}
