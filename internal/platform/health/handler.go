// Package health exposes liveness, readiness, and health check endpoints
// used by orchestrators (e.g. Kubernetes) and monitoring systems.
package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/my-golang/pkg/response"
)

// Status describes a dependency's health state.
type Status string

// Status values represent the health state of the application.
const (
	StatusUp   Status = "up"
	StatusDown Status = "down"
)

// Pinger is satisfied by any dependency capable of reporting its own
// health (e.g. *database.Postgres and *cache.Cache).
type Pinger interface {
	HealthCheck(ctx context.Context) error
}

// Handler serves the health, readiness, and liveness endpoints.
type Handler struct {
	db        Pinger
	cache     Pinger
	version   string
	startedAt time.Time
}

// NewHandler creates a new health Handler.
func NewHandler(db Pinger, cache Pinger, version string) *Handler {
	return &Handler{
		db:        db,
		cache:     cache,
		version:   version,
		startedAt: time.Now(),
	}
}

// dependencyStatus reports the health of a single dependency.
type dependencyStatus struct {
	Status Status `json:"status"`
	Error  string `json:"error,omitempty"`
}

// healthResponse is the payload returned by GET /health.
type healthResponse struct {
	Status    Status                      `json:"status"`
	Version   string                      `json:"version"`
	Uptime    string                      `json:"uptime"`
	Databases map[string]dependencyStatus `json:"dependencies"`
}

// Health reports overall application health, including database and cache
// status, uptime, and version.
//
// Intentionally excluded from the generated Swagger spec: it is mounted
// unversioned at the root (/health) for infra probes (e.g. Kubernetes),
// whereas Swagger's single global basePath is scoped to the versioned
// business API (/api/v1) and would otherwise document a misleading path.
func (h *Handler) Health(c *gin.Context) {
	ctx := c.Request.Context()

	dbStatus := h.checkDependency(ctx, h.db)
	cacheStatus := h.checkDependency(ctx, h.cache)

	overall := StatusUp
	httpStatus := http.StatusOK
	if dbStatus.Status == StatusDown || cacheStatus.Status == StatusDown {
		overall = StatusDown
		httpStatus = http.StatusServiceUnavailable
	}

	payload := healthResponse{
		Status:  overall,
		Version: h.version,
		Uptime:  time.Since(h.startedAt).String(),
		Databases: map[string]dependencyStatus{
			"postgres": dbStatus,
			"redis":    cacheStatus,
		},
	}

	if overall == StatusUp {
		response.Success(c, httpStatus, "service is healthy", payload)
		return
	}
	response.Success(c, httpStatus, "service is unhealthy", payload)
}

// Ready reports whether the application is ready to receive traffic
// (dependencies reachable). See Health for why this is excluded from the
// generated Swagger spec.
func (h *Handler) Ready(c *gin.Context) {
	ctx := c.Request.Context()

	if h.checkDependency(ctx, h.db).Status == StatusDown ||
		h.checkDependency(ctx, h.cache).Status == StatusDown {
		response.Success(c, http.StatusServiceUnavailable, "service is not ready", nil)
		return
	}

	response.Success(c, http.StatusOK, "service is ready", nil)
}

// Live reports whether the application process is alive. See Health for
// why this is excluded from the generated Swagger spec.
func (h *Handler) Live(c *gin.Context) {
	response.Success(c, http.StatusOK, "service is alive", nil)
}

func (h *Handler) checkDependency(ctx context.Context, p Pinger) dependencyStatus {
	if err := p.HealthCheck(ctx); err != nil {
		return dependencyStatus{Status: StatusDown, Error: err.Error()}
	}
	return dependencyStatus{Status: StatusUp}
}
