package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/my-golang/internal/platform/security"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/response"
)

// Authenticate returns middleware that validates a Bearer access token and
// stores the authenticated user id in the Gin context. Validation is
// stateless and does not query the database.
func Authenticate(jwt *security.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader(HeaderAuthorization)
		if header == "" {
			response.Error(c, apperrors.NewUnauthorizedError("missing authorization header"))
			c.Abort()
			return
		}

		if !strings.HasPrefix(header, authorizationScheme) {
			response.Error(c, apperrors.NewUnauthorizedError("invalid authorization scheme"))
			c.Abort()
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(header, authorizationScheme))
		if token == "" {
			response.Error(c, apperrors.NewUnauthorizedError("missing access token"))
			c.Abort()
			return
		}

		userID, err := jwt.ParseAccessToken(token)
		if err != nil {
			response.Error(c, apperrors.NewUnauthorizedError("invalid or expired access token"))
			c.Abort()
			return
		}

		c.Set(ContextKeyUserID, userID.String())
		c.Next()
	}
}
