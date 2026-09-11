package app

import (
	"fmt"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/yourorg/my-golang/docs" // swagger docs, registered via init()
	"github.com/yourorg/my-golang/internal/modules/user"
	"github.com/yourorg/my-golang/internal/platform/health"
)

// container is the dependency-injection composition root for all feature
// modules. It wires each module's repository, service, and handler from
// the shared infrastructure in App, keeping wiring centralized so feature
// packages stay independently constructable and removable.
type container struct {
	healthHandler *health.Handler
	userHandler   *user.Handler
	apiVersion    string
	isProd        bool
}

func newContainer(a *App) *container {
	userRepo := user.NewRepository(a.DB.Pool)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService)

	healthHandler := health.NewHandler(a.DB, a.Cache, a.Config.App.Version)

	return &container{
		healthHandler: healthHandler,
		userHandler:   userHandler,
		apiVersion:    a.Config.App.APIVersion,
		isProd:        a.Config.IsProduction(),
	}
}

// registerRoutes mounts every feature's routes onto the engine. Health
// endpoints are unversioned; all business features are mounted under the
// configurable API version prefix (e.g. /api/v1).
func (c *container) registerRoutes(engine *gin.Engine) {
	health.RegisterRoutes(engine, c.healthHandler)

	if !c.isProd {
		engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	api := engine.Group(fmt.Sprintf("/api/%s", c.apiVersion))

	user.RegisterRoutes(api, c.userHandler)
}
