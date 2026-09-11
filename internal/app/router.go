package app

import (
	"github.com/gin-gonic/gin"

	"github.com/yourorg/my-golang/internal/platform/middleware"
)

// NewRouter builds the Gin engine, registers global middleware in order,
// and mounts all feature routes via the composition container.
func NewRouter(a *App) *gin.Engine {
	if a.Config.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()

	engine.Use(
		middleware.Recovery(a.Logger),
		middleware.RequestID(),
		middleware.Logger(a.Logger),
		middleware.SecureHeaders(),
		middleware.CORS(a.Config.CORS),
		middleware.BodyLimit(a.Config.HTTP.MaxBodyBytes),
		middleware.Timeout(a.Config.HTTP.RequestTimeout),
		middleware.RateLimiter(a.Cache, a.Config.RateLimit),
	)

	newContainer(a).registerRoutes(engine)

	return engine
}
