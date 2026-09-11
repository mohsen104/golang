package user_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/yourorg/my-golang/internal/modules/user"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/response"
)

// mockService is a testify-based mock implementing user.Service.
type mockService struct {
	mock.Mock
}

func (m *mockService) Create(ctx context.Context, req user.CreateUserRequest) (user.Response, error) {
	args := m.Called(ctx, req)
	resp, _ := args.Get(0).(user.Response)
	return resp, args.Error(1)
}

func (m *mockService) GetByID(ctx context.Context, id string) (user.Response, error) {
	args := m.Called(ctx, id)
	resp, _ := args.Get(0).(user.Response)
	return resp, args.Error(1)
}

func (m *mockService) Update(ctx context.Context, id string, req user.UpdateUserRequest) (user.Response, error) {
	args := m.Called(ctx, id, req)
	resp, _ := args.Get(0).(user.Response)
	return resp, args.Error(1)
}

func (m *mockService) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockService) List(ctx context.Context, req user.ListUsersRequest) (user.ListResponse, error) {
	args := m.Called(ctx, req)
	resp, _ := args.Get(0).(user.ListResponse)
	return resp, args.Error(1)
}

func newTestRouter(h *user.Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	user.RegisterRoutes(router, h)
	return router
}

func TestUserHandler_Get_NotFound(t *testing.T) {
	t.Parallel()

	svc := new(mockService)
	svc.On("GetByID", mock.Anything, "missing-id").
		Return(user.Response{}, apperrors.NewNotFoundError("user not found"))

	router := newTestRouter(user.NewHandler(svc))

	req := httptest.NewRequest(http.MethodGet, "/users/missing-id", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)

	var envelope response.Envelope
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &envelope))
	assert.False(t, envelope.Success)
}

func TestUserHandler_Create(t *testing.T) {
	t.Parallel()

	svc := new(mockService)
	svc.On("Create", mock.Anything, user.CreateUserRequest{Email: "new@example.com", Password: "Str0ngP@ssword!"}).
		Return(user.Response{ID: "some-id", Email: "new@example.com"}, nil)

	router := newTestRouter(user.NewHandler(svc))

	body, _ := json.Marshal(user.CreateUserRequest{Email: "new@example.com", Password: "Str0ngP@ssword!"})
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
}

func TestUserHandler_Create_ValidationError(t *testing.T) {
	t.Parallel()

	svc := new(mockService)
	router := newTestRouter(user.NewHandler(svc))

	body, _ := json.Marshal(user.CreateUserRequest{Email: "not-an-email", Password: "short"})
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	svc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestUserHandler_Delete(t *testing.T) {
	t.Parallel()

	svc := new(mockService)
	svc.On("Delete", mock.Anything, "some-id").Return(nil)

	router := newTestRouter(user.NewHandler(svc))

	req := httptest.NewRequest(http.MethodDelete, "/users/some-id", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestUserHandler_List(t *testing.T) {
	t.Parallel()

	svc := new(mockService)
	svc.On("List", mock.Anything, mock.AnythingOfType("user.ListUsersRequest")).
		Return(user.ListResponse{Items: []user.Response{{Email: "a@example.com"}}}, nil)

	router := newTestRouter(user.NewHandler(svc))

	req := httptest.NewRequest(http.MethodGet, "/users?page=1&limit=10", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}
