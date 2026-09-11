package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/my-golang/pkg/response"
)

// Timeout returns a middleware that bounds request processing to d and
// responds with 504 Gateway Timeout if the handler chain does not finish
// in time. The request context deadline is propagated so downstream
// database/Redis calls are cancelled promptly.
func Timeout(d time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), d)
		defer cancel()

		c.Request = c.Request.WithContext(ctx)

		done := make(chan struct{})
		go func() {
			defer close(done)
			c.Next()
		}()

		select {
		case <-done:
			return
		case <-ctx.Done():
			if !c.Writer.Written() {
				c.AbortWithStatusJSON(http.StatusGatewayTimeout, response.Envelope{
					Success: false,
					Message: "request timed out",
					Data:    nil,
					Errors:  nil,
				})
			}
		}
	}
}
