package app

import (
	"fmt"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/yourorg/my-golang/docs" // swagger docs, registered via init()
	"github.com/yourorg/my-golang/internal/modules/auth"
	"github.com/yourorg/my-golang/internal/modules/rbac"
	"github.com/yourorg/my-golang/internal/modules/user"
	"github.com/yourorg/my-golang/internal/platform/health"
	"github.com/yourorg/my-golang/internal/platform/middleware"
	"github.com/yourorg/my-golang/internal/platform/security"
)

// container is the dependency-injection composition root for all feature
// modules. It wires each module's repository, service, and handler from
// the shared infrastructure in App, keeping wiring centralized so feature
// packages stay independently constructable and removable.
type container struct {
	healthHandler *health.Handler
	userHandler   *user.Handler
	authHandler   *auth.Handler
	rbacHandler   *rbac.Handler
	rbacService   rbac.Service
	authenticate  gin.HandlerFunc
	apiVersion    string
	isProd        bool
}

func newContainer(a *App) *container {
	jwtManager := security.NewJWTManager(
		a.Config.JWT.Secret,
		a.Config.JWT.Issuer,
		a.Config.JWT.AccessTokenTTL,
	)

	userRepo := user.NewRepository(a.DB.Pool)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService)

	sessionRepo := auth.NewSessionRepository(a.DB.Pool)
	resetTokenRepo := auth.NewResetTokenRepository(a.DB.Pool)
	authService := auth.NewService(
		userRepo,
		sessionRepo,
		resetTokenRepo,
		a.TxManager,
		jwtManager,
		a.Config.JWT,
		a.Config.Auth,
		a.Config.App.FrontendURL,
		a.Logger,
	)
	authHandler := auth.NewHandler(authService)

	rbacRepo := rbac.NewRepository(a.DB.Pool)
	rbacService := rbac.NewService(rbacRepo, userRepo)
	rbacHandler := rbac.NewHandler(rbacService)

	healthHandler := health.NewHandler(a.DB, a.Cache, a.Config.App.Version)

	return &container{
		healthHandler: healthHandler,
		userHandler:   userHandler,
		authHandler:   authHandler,
		rbacHandler:   rbacHandler,
		rbacService:   rbacService,
		authenticate:  middleware.Authenticate(jwtManager),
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
	require := func(permission string) gin.HandlerFunc {
		return middleware.RequirePermission(c.rbacService, permission)
	}

	auth.RegisterRoutes(api, c.authHandler, c.authenticate)
	user.RegisterRoutes(api, c.userHandler, c.authenticate, require)
	rbac.RegisterRoutes(api, c.rbacHandler, c.authenticate, require)
}
