package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/my-golang/internal/platform/cache"
	"github.com/yourorg/my-golang/internal/platform/config"
	"github.com/yourorg/my-golang/pkg/response"
)

// RateLimiter returns a Redis-backed fixed-window rate limiting middleware,
// keyed per client IP. Limits are configurable via RateLimitConfig.
func RateLimiter(c *cache.Cache, cfg config.RateLimitConfig) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		key := fmt.Sprintf("rate_limit:%s", ctx.ClientIP())

		count, err := c.Incr(ctx.Request.Context(), key)
		if err != nil {
			// Fail open: if Redis is unavailable, do not block traffic on a
			// non-critical dependency.
			ctx.Next()
			return
		}

		if count == 1 {
			_ = c.Expire(ctx.Request.Context(), key, cfg.Window)
		}

		if count > int64(cfg.RequestsPerWindow) {
			ctx.Header("Retry-After", cfg.Window.String())
			ctx.AbortWithStatusJSON(http.StatusTooManyRequests, response.Envelope{
				Success: false,
				Message: "rate limit exceeded, please try again later",
				Data:    nil,
				Errors:  nil,
			})
			return
		}

		ctx.Next()
	}
}
