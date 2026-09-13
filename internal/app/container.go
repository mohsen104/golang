package app

import (
	"fmt"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/yourorg/my-golang/docs" // swagger docs, registered via init()
	"github.com/yourorg/my-golang/internal/modules/audit"
	"github.com/yourorg/my-golang/internal/modules/auth"
	"github.com/yourorg/my-golang/internal/modules/permission"
	"github.com/yourorg/my-golang/internal/modules/province"
	"github.com/yourorg/my-golang/internal/modules/role"
	rolepermission "github.com/yourorg/my-golang/internal/modules/role_permission"
	"github.com/yourorg/my-golang/internal/modules/user"
	userrole "github.com/yourorg/my-golang/internal/modules/user_role"
	"github.com/yourorg/my-golang/internal/platform/health"
	"github.com/yourorg/my-golang/internal/platform/middleware"
	"github.com/yourorg/my-golang/internal/platform/security"
)

// container is the dependency-injection composition root for all feature
// modules. It wires each module's repository, service, and handler from
// the shared infrastructure in App, keeping wiring centralized so feature
// packages stay independently constructable and removable.
type container struct {
	healthHandler         *health.Handler
	userHandler           *user.Handler
	authHandler           *auth.Handler
	roleHandler           *role.Handler
	permissionHandler     *permission.Handler
	rolePermissionHandler *rolepermission.Handler
	userRoleHandler       *userrole.Handler
	auditHandler          *audit.Handler
	provinceHandler       *province.Handler
	userRoleService       userrole.Service
	authenticate          gin.HandlerFunc
	auditMeta             gin.HandlerFunc
	apiVersion            string
	isProd                bool
}

func newContainer(a *App) *container {
	jwtManager := security.NewJWTManager(
		a.Config.JWT.Secret,
		a.Config.JWT.Issuer,
		a.Config.JWT.AccessTokenTTL,
	)

	auditRepo := audit.NewRepository(a.DB.Pool)
	auditService := audit.NewService(auditRepo)
	auditHandler := audit.NewHandler(auditService)

	userRepo := user.NewRepository(a.DB.Pool)
	userService := user.NewService(userRepo, a.TxManager, auditService)
	userHandler := user.NewHandler(userService)

	sessionRepo := auth.NewSessionRepository(a.DB.Pool)
	authService := auth.NewService(
		userRepo,
		sessionRepo,
		a.TxManager,
		auditService,
		jwtManager,
		a.Config.JWT,
		a.Logger,
	)
	authHandler := auth.NewHandler(authService)

	roleRepo := role.NewRepository(a.DB.Pool)
	roleService := role.NewService(roleRepo, a.TxManager, auditService)
	roleHandler := role.NewHandler(roleService)

	permissionRepo := permission.NewRepository(a.DB.Pool)
	permissionService := permission.NewService(permissionRepo, a.TxManager, auditService)
	permissionHandler := permission.NewHandler(permissionService)

	rolePermissionRepo := rolepermission.NewRepository(a.DB.Pool)
	rolePermissionService := rolepermission.NewService(
		rolePermissionRepo,
		roleRepo,
		permissionRepo,
		a.TxManager,
		auditService,
	)
	rolePermissionHandler := rolepermission.NewHandler(rolePermissionService)

	userRoleRepo := userrole.NewRepository(a.DB.Pool)
	userRoleService := userrole.NewService(userRoleRepo, userRepo, roleRepo, a.TxManager, auditService)
	userRoleHandler := userrole.NewHandler(userRoleService)

	provinceRepo := province.NewRepository(a.DB.Pool)
	provinceService := province.NewService(provinceRepo, a.TxManager, auditService, a.Cache, a.Logger)
	provinceHandler := province.NewHandler(provinceService)

	healthHandler := health.NewHandler(a.DB, a.Cache, a.Config.App.Version)

	return &container{
		healthHandler:         healthHandler,
		userHandler:           userHandler,
		authHandler:           authHandler,
		roleHandler:           roleHandler,
		permissionHandler:     permissionHandler,
		rolePermissionHandler: rolePermissionHandler,
		userRoleHandler:       userRoleHandler,
		auditHandler:          auditHandler,
		provinceHandler:       provinceHandler,
		userRoleService:       userRoleService,
		authenticate:          middleware.Authenticate(jwtManager),
		auditMeta:             audit.AttachMeta(),
		apiVersion:            a.Config.App.APIVersion,
		isProd:                a.Config.IsProduction(),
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
	require := func(permissionKey string) gin.HandlerFunc {
		return middleware.RequirePermission(c.userRoleService, permissionKey)
	}

	auth.RegisterRoutes(api, c.authHandler, c.authenticate, c.auditMeta)
	user.RegisterRoutes(api, c.userHandler, c.authenticate, c.auditMeta, require)
	role.RegisterRoutes(api, c.roleHandler, c.authenticate, c.auditMeta, require)
	permission.RegisterRoutes(api, c.permissionHandler, c.authenticate, c.auditMeta, require)
	rolepermission.RegisterRoutes(api, c.rolePermissionHandler, c.authenticate, c.auditMeta, require)
	userrole.RegisterRoutes(api, c.userRoleHandler, c.authenticate, c.auditMeta, require)
	audit.RegisterRoutes(api, c.auditHandler, c.authenticate, c.auditMeta, require)
	province.RegisterRoutes(api, c.provinceHandler, c.authenticate, c.auditMeta, require)
}
