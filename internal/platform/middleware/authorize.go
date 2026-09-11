package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/response"
)

// PermissionChecker resolves whether a user holds a permission key.
type PermissionChecker interface {
	HasPermission(ctx context.Context, userID uuid.UUID, key string) (bool, error)
}

// RequirePermission returns middleware that denies the request with 403 when
// the authenticated user lacks the given permission key.
func RequirePermission(checker PermissionChecker, key string) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetString(ContextKeyUserID)
		userID, err := uuid.Parse(raw)
		if err != nil {
			response.Error(c, apperrors.NewUnauthorizedError("invalid or expired access token"))
			c.Abort()
			return
		}

		has, err := checker.HasPermission(c.Request.Context(), userID, key)
		if err != nil {
			response.Error(c, err)
			c.Abort()
			return
		}

		if !has {
			response.Error(c, apperrors.NewForbiddenError("insufficient permissions"))
			c.Abort()
			return
		}

		c.Next()
	}
}
