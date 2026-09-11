package user_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/yourorg/my-golang/internal/modules/user"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/pagination"
)

// mockRepository is a testify-based mock implementing user.Repository.
type mockRepository struct {
	mock.Mock
}

func (m *mockRepository) Create(ctx context.Context, u user.User) (user.User, error) {
	args := m.Called(ctx, u)
	result, _ := args.Get(0).(user.User)
	return result, args.Error(1)
}

func (m *mockRepository) GetByID(ctx context.Context, id uuid.UUID) (user.User, error) {
	args := m.Called(ctx, id)
	result, _ := args.Get(0).(user.User)
	return result, args.Error(1)
}

func (m *mockRepository) GetByEmail(ctx context.Context, email string) (user.User, error) {
	args := m.Called(ctx, email)
	result, _ := args.Get(0).(user.User)
	return result, args.Error(1)
}

func (m *mockRepository) Update(ctx context.Context, id uuid.UUID, params user.UpdateParams) (user.User, error) {
	args := m.Called(ctx, id, params)
	result, _ := args.Get(0).(user.User)
	return result, args.Error(1)
}

func (m *mockRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockRepository) List(ctx context.Context, req pagination.Request) ([]user.User, int64, error) {
	args := m.Called(ctx, req)
	result, _ := args.Get(0).([]user.User)
	return result, args.Get(1).(int64), args.Error(2)
}

func TestUserService_Create(t *testing.T) {
	t.Parallel()

	t.Run("successful creation", func(t *testing.T) {
		t.Parallel()

		repo := new(mockRepository)
		repo.On("GetByEmail", mock.Anything, "new@example.com").
			Return(user.User{}, user.ErrNotFound)
		repo.On("Create", mock.Anything, mock.AnythingOfType("user.User")).
			Return(user.User{Email: "new@example.com"}, nil)

		svc := user.NewService(repo)

		resp, err := svc.Create(context.Background(), user.CreateUserRequest{
			Email:    "new@example.com",
			Password: "Str0ngP@ssword!",
		})

		require.NoError(t, err)
		assert.Equal(t, "new@example.com", resp.Email)
		repo.AssertExpectations(t)
	})

	t.Run("email already exists", func(t *testing.T) {
		t.Parallel()

		repo := new(mockRepository)
		repo.On("GetByEmail", mock.Anything, "existing@example.com").
			Return(user.User{Email: "existing@example.com"}, nil)

		svc := user.NewService(repo)

		_, err := svc.Create(context.Background(), user.CreateUserRequest{
			Email:    "existing@example.com",
			Password: "Str0ngP@ssword!",
		})

		require.Error(t, err)
		var appErr *apperrors.AppError
		require.True(t, apperrors.As(err, &appErr))
		assert.Equal(t, apperrors.TypeConflict, appErr.Type)
	})
}

func TestUserService_GetByID(t *testing.T) {
	t.Parallel()

	t.Run("found", func(t *testing.T) {
		t.Parallel()

		id := uuid.New()
		repo := new(mockRepository)
		repo.On("GetByID", mock.Anything, id).Return(user.User{Email: "jane@example.com"}, nil)

		svc := user.NewService(repo)

		resp, err := svc.GetByID(context.Background(), id.String())
		require.NoError(t, err)
		assert.Equal(t, "jane@example.com", resp.Email)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		id := uuid.New()
		repo := new(mockRepository)
		repo.On("GetByID", mock.Anything, id).Return(user.User{}, user.ErrNotFound)

		svc := user.NewService(repo)

		_, err := svc.GetByID(context.Background(), id.String())
		require.Error(t, err)
		var appErr *apperrors.AppError
		require.True(t, apperrors.As(err, &appErr))
		assert.Equal(t, apperrors.TypeNotFound, appErr.Type)
	})

	t.Run("invalid id format", func(t *testing.T) {
		t.Parallel()

		repo := new(mockRepository)
		svc := user.NewService(repo)

		_, err := svc.GetByID(context.Background(), "not-a-uuid")
		require.Error(t, err)
		var appErr *apperrors.AppError
		require.True(t, apperrors.As(err, &appErr))
		assert.Equal(t, apperrors.TypeNotFound, appErr.Type)
	})
}

func TestUserService_Delete(t *testing.T) {
	t.Parallel()

	id := uuid.New()

	t.Run("successful delete", func(t *testing.T) {
		t.Parallel()

		repo := new(mockRepository)
		repo.On("SoftDelete", mock.Anything, id).Return(nil)

		svc := user.NewService(repo)

		err := svc.Delete(context.Background(), id.String())
		require.NoError(t, err)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		repo := new(mockRepository)
		repo.On("SoftDelete", mock.Anything, id).Return(user.ErrNotFound)

		svc := user.NewService(repo)

		err := svc.Delete(context.Background(), id.String())
		require.Error(t, err)
		var appErr *apperrors.AppError
		require.True(t, apperrors.As(err, &appErr))
		assert.Equal(t, apperrors.TypeNotFound, appErr.Type)
	})
}

func TestUserService_List(t *testing.T) {
	t.Parallel()

	repo := new(mockRepository)
	repo.On("List", mock.Anything, mock.AnythingOfType("pagination.Request")).
		Return([]user.User{{Email: "a@example.com"}, {Email: "b@example.com"}}, int64(2), nil)

	svc := user.NewService(repo)

	result, err := svc.List(context.Background(), user.ListUsersRequest{})
	require.NoError(t, err)
	assert.Len(t, result.Items, 2)
	assert.Equal(t, int64(2), result.Meta.Total)
}
