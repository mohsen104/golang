package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/yourorg/my-golang/internal/platform/middleware"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
)

type fakePermissionChecker struct {
	allowed map[string]bool
	err     error
}

func (f fakePermissionChecker) HasPermission(_ context.Context, userID uuid.UUID, key string) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	return f.allowed[userID.String()+":"+key], nil
}

func TestRequirePermissionAllowsGrantedUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := uuid.MustParse("018f0000-0000-7000-8000-000000000010")
	checker := fakePermissionChecker{
		allowed: map[string]bool{userID.String() + ":users.read": true},
	}

	router := gin.New()
	router.GET("/users", func(c *gin.Context) {
		c.Set(middleware.ContextKeyUserID, userID.String())
		c.Next()
	}, middleware.RequirePermission(checker, "users.read"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
}

func TestRequirePermissionDeniesMissingPermission(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := uuid.MustParse("018f0000-0000-7000-8000-000000000010")
	checker := fakePermissionChecker{allowed: map[string]bool{}}

	router := gin.New()
	router.GET("/users", func(c *gin.Context) {
		c.Set(middleware.ContextKeyUserID, userID.String())
		c.Next()
	}, middleware.RequirePermission(checker, "users.read"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestRequirePermissionPropagatesCheckerError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := uuid.MustParse("018f0000-0000-7000-8000-000000000010")
	checker := fakePermissionChecker{err: apperrors.NewInternalError(nil)}

	router := gin.New()
	router.GET("/users", func(c *gin.Context) {
		c.Set(middleware.ContextKeyUserID, userID.String())
		c.Next()
	}, middleware.RequirePermission(checker, "users.read"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
}
