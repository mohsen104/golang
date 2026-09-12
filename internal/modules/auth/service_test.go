package auth_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/yourorg/my-golang/internal/modules/audit"
	"github.com/yourorg/my-golang/internal/modules/auth"
	"github.com/yourorg/my-golang/internal/modules/user"
	"github.com/yourorg/my-golang/internal/platform/config"
	"github.com/yourorg/my-golang/internal/platform/security"
	"github.com/yourorg/my-golang/internal/platform/utils"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/pagination"
)

type fakeUserRepo struct {
	byEmail map[string]user.User
	byID    map[uuid.UUID]user.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{
		byEmail: make(map[string]user.User),
		byID:    make(map[uuid.UUID]user.User),
	}
}

func (r *fakeUserRepo) Create(_ context.Context, u user.User) (user.User, error) {
	if _, ok := r.byEmail[u.Email]; ok {
		return user.User{}, user.ErrEmailAlreadyExists
	}
	now := time.Now().UTC()
	u.CreatedAt = now
	u.UpdatedAt = now
	r.byEmail[u.Email] = u
	r.byID[u.ID] = u
	return u, nil
}

func (r *fakeUserRepo) GetByID(_ context.Context, id uuid.UUID) (user.User, error) {
	u, ok := r.byID[id]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	return u, nil
}

func (r *fakeUserRepo) GetByEmail(_ context.Context, email string) (user.User, error) {
	u, ok := r.byEmail[email]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	return u, nil
}

func (r *fakeUserRepo) Update(_ context.Context, id uuid.UUID, params user.UpdateParams) (user.User, error) {
	u, ok := r.byID[id]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	if params.Email != nil {
		delete(r.byEmail, u.Email)
		u.Email = *params.Email
	}
	if params.PasswordHash != nil {
		u.PasswordHash = *params.PasswordHash
	}
	u.UpdatedAt = time.Now().UTC()
	r.byID[id] = u
	r.byEmail[u.Email] = u
	return u, nil
}

func (r *fakeUserRepo) SoftDelete(_ context.Context, id uuid.UUID) error {
	u, ok := r.byID[id]
	if !ok {
		return user.ErrNotFound
	}
	delete(r.byEmail, u.Email)
	delete(r.byID, id)
	return nil
}

func (r *fakeUserRepo) List(_ context.Context, _ pagination.Request) ([]user.User, int64, error) {
	return nil, 0, nil
}

type fakeSessionRepo struct {
	byHash map[string]auth.Session
	byID   map[uuid.UUID]auth.Session
}

func newFakeSessionRepo() *fakeSessionRepo {
	return &fakeSessionRepo{
		byHash: make(map[string]auth.Session),
		byID:   make(map[uuid.UUID]auth.Session),
	}
}

func (r *fakeSessionRepo) Create(_ context.Context, s auth.Session) (auth.Session, error) {
	now := time.Now().UTC()
	s.CreatedAt = now
	s.UpdatedAt = now
	r.byHash[s.RefreshTokenHash] = s
	r.byID[s.ID] = s
	return s, nil
}

func (r *fakeSessionRepo) GetByID(_ context.Context, id uuid.UUID) (auth.Session, error) {
	s, ok := r.byID[id]
	if !ok {
		return auth.Session{}, auth.ErrSessionNotFound
	}
	return s, nil
}

func (r *fakeSessionRepo) GetByRefreshTokenHash(_ context.Context, hash string) (auth.Session, error) {
	s, ok := r.byHash[hash]
	if !ok {
		return auth.Session{}, auth.ErrSessionNotFound
	}
	return s, nil
}

func (r *fakeSessionRepo) ListByUserID(_ context.Context, userID uuid.UUID) ([]auth.Session, error) {
	out := make([]auth.Session, 0)
	for _, s := range r.byID {
		if s.UserID == userID {
			out = append(out, s)
		}
	}
	return out, nil
}

func (r *fakeSessionRepo) Revoke(_ context.Context, id uuid.UUID) (auth.Session, error) {
	s, ok := r.byID[id]
	if !ok || s.IsRevoked() {
		return auth.Session{}, auth.ErrSessionNotFound
	}
	now := time.Now().UTC()
	s.RevokedAt = &now
	s.UpdatedAt = now
	r.byID[id] = s
	r.byHash[s.RefreshTokenHash] = s
	return s, nil
}

func (r *fakeSessionRepo) MarkReplaced(_ context.Context, id, replacedBy uuid.UUID) (auth.Session, error) {
	s, ok := r.byID[id]
	if !ok {
		return auth.Session{}, auth.ErrSessionNotFound
	}
	now := time.Now().UTC()
	if s.RevokedAt == nil {
		s.RevokedAt = &now
	}
	s.ReplacedBy = &replacedBy
	s.UpdatedAt = now
	r.byID[id] = s
	r.byHash[s.RefreshTokenHash] = s
	return s, nil
}

func (r *fakeSessionRepo) RevokeAllForUser(_ context.Context, userID uuid.UUID) error {
	now := time.Now().UTC()
	for id, s := range r.byID {
		if s.UserID == userID && !s.IsRevoked() {
			s.RevokedAt = &now
			s.UpdatedAt = now
			r.byID[id] = s
			r.byHash[s.RefreshTokenHash] = s
		}
	}
	return nil
}

type fakeResetTokenRepo struct {
	byHash map[string]auth.PasswordResetToken
	byID   map[uuid.UUID]auth.PasswordResetToken
}

func newFakeResetTokenRepo() *fakeResetTokenRepo {
	return &fakeResetTokenRepo{
		byHash: make(map[string]auth.PasswordResetToken),
		byID:   make(map[uuid.UUID]auth.PasswordResetToken),
	}
}

func (r *fakeResetTokenRepo) Create(_ context.Context, t auth.PasswordResetToken) (auth.PasswordResetToken, error) {
	t.CreatedAt = time.Now().UTC()
	r.byHash[t.TokenHash] = t
	r.byID[t.ID] = t
	return t, nil
}

func (r *fakeResetTokenRepo) GetByTokenHash(_ context.Context, hash string) (auth.PasswordResetToken, error) {
	t, ok := r.byHash[hash]
	if !ok {
		return auth.PasswordResetToken{}, auth.ErrResetTokenNotFound
	}
	return t, nil
}

func (r *fakeResetTokenRepo) MarkUsed(_ context.Context, id uuid.UUID) (auth.PasswordResetToken, error) {
	t, ok := r.byID[id]
	if !ok || t.IsUsed() {
		return auth.PasswordResetToken{}, auth.ErrResetTokenNotFound
	}
	now := time.Now().UTC()
	t.UsedAt = &now
	r.byID[id] = t
	r.byHash[t.TokenHash] = t
	return t, nil
}

type nopTxManager struct{}

func (nopTxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

type nopAuditor struct{}

func (nopAuditor) Record(context.Context, audit.Entry) error { return nil }

func newTestService(
	users *fakeUserRepo,
	sessions *fakeSessionRepo,
	resets *fakeResetTokenRepo,
) auth.Service {
	jwt := security.NewJWTManager("test-secret-at-least-32-characters!", "my-golang", 15*time.Minute)
	return auth.NewService(
		users,
		sessions,
		resets,
		nopTxManager{},
		nopAuditor{},
		jwt,
		config.JWTConfig{
			Secret:          "test-secret-at-least-32-characters!",
			AccessTokenTTL:  15 * time.Minute,
			RefreshTokenTTL: 30 * 24 * time.Hour,
			Issuer:          "my-golang",
		},
		config.AuthConfig{PasswordResetTokenTTL: time.Hour},
		"http://localhost:3000",
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
}

func TestRegisterLoginRefreshLogout(t *testing.T) {
	users := newFakeUserRepo()
	sessions := newFakeSessionRepo()
	resets := newFakeResetTokenRepo()
	svc := newTestService(users, sessions, resets)
	ctx := context.Background()
	client := auth.ClientInfo{UserAgent: "test", IPAddress: "127.0.0.1"}

	registered, err := svc.Register(ctx, auth.CredentialsRequest{
		Email:    "user@example.com",
		Password: "Str0ngP@ss!",
	}, client)
	require.NoError(t, err)
	require.NotEmpty(t, registered.AccessToken)
	require.NotEmpty(t, registered.RefreshToken)
	require.Equal(t, int64(900), registered.AccessTokenExpiresIn)
	require.Equal(t, int64(2592000), registered.RefreshTokenExpiresIn)

	loggedIn, err := svc.Login(ctx, auth.CredentialsRequest{
		Email:    "user@example.com",
		Password: "Str0ngP@ss!",
	}, client)
	require.NoError(t, err)
	require.NotEmpty(t, loggedIn.RefreshToken)

	refreshed, err := svc.Refresh(ctx, loggedIn.RefreshToken, client)
	require.NoError(t, err)
	require.NotEmpty(t, refreshed.RefreshToken)
	require.NotEqual(t, loggedIn.RefreshToken, refreshed.RefreshToken)

	_, err = svc.Refresh(ctx, loggedIn.RefreshToken, client)
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, apperrors.As(err, &appErr))
	require.Equal(t, apperrors.TypeUnauthorized, appErr.Type)

	require.NoError(t, svc.Logout(ctx, refreshed.RefreshToken))

	_, err = svc.Refresh(ctx, refreshed.RefreshToken, client)
	require.Error(t, err)
}

func TestLoginRejectsBadPassword(t *testing.T) {
	users := newFakeUserRepo()
	hash, err := security.HashPassword("Str0ngP@ss!")
	require.NoError(t, err)
	id, err := utils.NewUUIDv7()
	require.NoError(t, err)
	_, err = users.Create(context.Background(), user.User{
		BaseModel:    utils.BaseModel{ID: id},
		Email:        "user@example.com",
		PasswordHash: hash,
	})
	require.NoError(t, err)

	svc := newTestService(users, newFakeSessionRepo(), newFakeResetTokenRepo())
	_, err = svc.Login(context.Background(), auth.CredentialsRequest{
		Email:    "user@example.com",
		Password: "wrong-password",
	}, auth.ClientInfo{})
	require.Error(t, err)

	var appErr *apperrors.AppError
	require.True(t, apperrors.As(err, &appErr))
	require.Equal(t, apperrors.TypeUnauthorized, appErr.Type)
}

func TestForgotAndResetPassword(t *testing.T) {
	users := newFakeUserRepo()
	sessions := newFakeSessionRepo()
	resets := newFakeResetTokenRepo()
	svc := newTestService(users, sessions, resets)
	ctx := context.Background()

	registered, err := svc.Register(ctx, auth.CredentialsRequest{
		Email:    "reset@example.com",
		Password: "OldStr0ngP@",
	}, auth.ClientInfo{})
	require.NoError(t, err)
	require.NotEmpty(t, registered.RefreshToken)

	require.NoError(t, svc.ForgotPassword(ctx, "missing@example.com"))
	require.Empty(t, resets.byHash)

	require.NoError(t, svc.ForgotPassword(ctx, "reset@example.com"))
	require.Len(t, resets.byHash, 1)

	var stored auth.PasswordResetToken
	for _, tkn := range resets.byHash {
		stored = tkn
	}
	require.NotEqual(t, "", stored.TokenHash)
	require.Len(t, stored.TokenHash, 64)

	knownToken := "known-reset-token"
	id, err := utils.NewUUIDv7()
	require.NoError(t, err)
	u := users.byEmail["reset@example.com"]
	token := auth.PasswordResetToken{
		ID:        id,
		UserID:    u.ID,
		TokenHash: security.HashToken(knownToken),
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	_, err = resets.Create(ctx, token)
	require.NoError(t, err)

	require.NoError(t, svc.ResetPassword(ctx, auth.ResetPasswordRequest{
		Token:    knownToken,
		Password: "NewStr0ngP@",
	}))

	_, err = svc.Login(ctx, auth.CredentialsRequest{
		Email:    "reset@example.com",
		Password: "NewStr0ngP@",
	}, auth.ClientInfo{})
	require.NoError(t, err)

	_, err = svc.Refresh(ctx, registered.RefreshToken, auth.ClientInfo{})
	require.Error(t, err)
}

func TestChangePasswordRevokesSessions(t *testing.T) {
	users := newFakeUserRepo()
	sessions := newFakeSessionRepo()
	svc := newTestService(users, sessions, newFakeResetTokenRepo())
	ctx := context.Background()

	registered, err := svc.Register(ctx, auth.CredentialsRequest{
		Email:    "change@example.com",
		Password: "OldStr0ngP@",
	}, auth.ClientInfo{})
	require.NoError(t, err)

	u := users.byEmail["change@example.com"]

	err = svc.ChangePassword(ctx, u.ID.String(), auth.ChangePasswordRequest{
		CurrentPassword: "wrong-password",
		NewPassword:     "NewStr0ngP@",
	})
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, apperrors.As(err, &appErr))
	require.Equal(t, apperrors.TypeUnauthorized, appErr.Type)

	require.NoError(t, svc.ChangePassword(ctx, u.ID.String(), auth.ChangePasswordRequest{
		CurrentPassword: "OldStr0ngP@",
		NewPassword:     "NewStr0ngP@",
	}))

	_, err = svc.Login(ctx, auth.CredentialsRequest{
		Email:    "change@example.com",
		Password: "NewStr0ngP@",
	}, auth.ClientInfo{})
	require.NoError(t, err)

	_, err = svc.Refresh(ctx, registered.RefreshToken, auth.ClientInfo{})
	require.Error(t, err)
}

func TestListAndRevokeSessions(t *testing.T) {
	users := newFakeUserRepo()
	sessions := newFakeSessionRepo()
	svc := newTestService(users, sessions, newFakeResetTokenRepo())
	ctx := context.Background()

	_, err := svc.Register(ctx, auth.CredentialsRequest{
		Email:    "sessions@example.com",
		Password: "Str0ngP@ss!",
	}, auth.ClientInfo{UserAgent: "ua", IPAddress: "127.0.0.1"})
	require.NoError(t, err)

	u := users.byEmail["sessions@example.com"]

	listed, err := svc.ListSessions(ctx, u.ID.String())
	require.NoError(t, err)
	require.Len(t, listed, 1)

	otherID, err := utils.NewUUIDv7()
	require.NoError(t, err)
	foreignID, err := utils.NewUUIDv7()
	require.NoError(t, err)
	_, err = sessions.Create(ctx, auth.Session{
		ID:               foreignID,
		UserID:           otherID,
		RefreshTokenHash: "foreign-hash",
		ExpiresAt:        time.Now().UTC().Add(time.Hour),
	})
	require.NoError(t, err)

	err = svc.RevokeSession(ctx, u.ID.String(), foreignID.String())
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, apperrors.As(err, &appErr))
	require.Equal(t, apperrors.TypeNotFound, appErr.Type)

	require.NoError(t, svc.RevokeSession(ctx, u.ID.String(), listed[0].ID))

	own, err := sessions.GetByID(ctx, uuid.MustParse(listed[0].ID))
	require.NoError(t, err)
	require.True(t, own.IsRevoked())
}

func TestMe(t *testing.T) {
	users := newFakeUserRepo()
	svc := newTestService(users, newFakeSessionRepo(), newFakeResetTokenRepo())
	ctx := context.Background()

	_, err := svc.Register(ctx, auth.CredentialsRequest{
		Email:    "me@example.com",
		Password: "Str0ngP@ss!",
	}, auth.ClientInfo{})
	require.NoError(t, err)

	u := users.byEmail["me@example.com"]
	me, err := svc.Me(ctx, u.ID.String())
	require.NoError(t, err)
	require.Equal(t, "me@example.com", me.Email)
	require.Equal(t, u.ID.String(), me.ID)
}
