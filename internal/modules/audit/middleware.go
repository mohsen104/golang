package audit

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yourorg/my-golang/internal/platform/middleware"
)

// AttachMeta copies IP address, user agent, request ID, and authenticated
// user ID from the Gin context onto the request context for audit recording.
// Register after Authenticate so actor_id is available on protected routes.
func AttachMeta() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := WithRequestMeta(c.Request.Context(), MetaFromGin(c))
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// MetaFromGin builds RequestMeta from Gin context keys and the HTTP request.
func MetaFromGin(c *gin.Context) RequestMeta {
	meta := RequestMeta{
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		RequestID: c.GetString(middleware.ContextKeyRequestID),
	}

	if userID := c.GetString(middleware.ContextKeyUserID); userID != "" {
		if id, err := uuid.Parse(userID); err == nil {
			meta.ActorID = &id
		}
	}

	return meta
}
