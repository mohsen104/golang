package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/yourorg/my-golang/internal/platform/middleware"
	"github.com/yourorg/my-golang/internal/platform/security"
)

func TestAuthenticateSetsUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	jwt := security.NewJWTManager("test-secret-at-least-32-characters!", "my-golang", time.Minute)
	userID := uuid.MustParse("018f0000-0000-7000-8000-000000000010")
	token, err := jwt.IssueAccessToken(userID)
	require.NoError(t, err)

	router := gin.New()
	router.GET("/protected", middleware.Authenticate(jwt), func(c *gin.Context) {
		c.String(http.StatusOK, c.GetString(middleware.ContextKeyUserID))
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set(middleware.HeaderAuthorization, "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, userID.String(), rec.Body.String())
}

func TestAuthenticateRejectsMissingHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	jwt := security.NewJWTManager("test-secret-at-least-32-characters!", "my-golang", time.Minute)
	router := gin.New()
	router.GET("/protected", middleware.Authenticate(jwt), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestAuthenticateRejectsMalformedScheme(t *testing.T) {
	gin.SetMode(gin.TestMode)

	jwt := security.NewJWTManager("test-secret-at-least-32-characters!", "my-golang", time.Minute)
	router := gin.New()
	router.GET("/protected", middleware.Authenticate(jwt), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set(middleware.HeaderAuthorization, "Basic abc")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestAuthenticateRejectsInvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	jwt := security.NewJWTManager("test-secret-at-least-32-characters!", "my-golang", time.Minute)
	router := gin.New()
	router.GET("/protected", middleware.Authenticate(jwt), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set(middleware.HeaderAuthorization, "Bearer not-a-jwt")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
}
