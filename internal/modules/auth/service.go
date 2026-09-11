package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/yourorg/my-golang/internal/modules/user"
	"github.com/yourorg/my-golang/internal/platform/config"
	"github.com/yourorg/my-golang/internal/platform/database"
	"github.com/yourorg/my-golang/internal/platform/security"
	"github.com/yourorg/my-golang/internal/platform/utils"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
)

// Service defines the Auth use cases.
type Service interface {
	Register(ctx context.Context, req CredentialsRequest, client ClientInfo) (TokenResponse, error)
	Login(ctx context.Context, req CredentialsRequest, client ClientInfo) (TokenResponse, error)
	Refresh(ctx context.Context, refreshToken string, client ClientInfo) (TokenResponse, error)
	Logout(ctx context.Context, refreshToken string) error
	ForgotPassword(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, req ResetPasswordRequest) error
	ChangePassword(ctx context.Context, userID string, req ChangePasswordRequest) error
	ListSessions(ctx context.Context, userID string) ([]SessionResponse, error)
	RevokeSession(ctx context.Context, userID, sessionID string) error
	Me(ctx context.Context, userID string) (user.Response, error)
}

type service struct {
	users       user.Repository
	sessions    SessionRepository
	resetTokens ResetTokenRepository
	tx          database.TxManager
	jwt         *security.JWTManager
	cfg         config.JWTConfig
	authCfg     config.AuthConfig
	frontendURL string
	log         *slog.Logger
}

// NewService creates a new auth Service.
func NewService(
	users user.Repository,
	sessions SessionRepository,
	resetTokens ResetTokenRepository,
	tx database.TxManager,
	jwt *security.JWTManager,
	jwtCfg config.JWTConfig,
	authCfg config.AuthConfig,
	frontendURL string,
	log *slog.Logger,
) Service {
	return &service{
		users:       users,
		sessions:    sessions,
		resetTokens: resetTokens,
		tx:          tx,
		jwt:         jwt,
		cfg:         jwtCfg,
		authCfg:     authCfg,
		frontendURL: strings.TrimRight(frontendURL, "/"),
		log:         log,
	}
}

func (s *service) Register(ctx context.Context, req CredentialsRequest, client ClientInfo) (TokenResponse, error) {
	if err := s.ensureEmailAvailable(ctx, req.Email); err != nil {
		return TokenResponse{}, err
	}

	hash, err := security.HashPassword(req.Password)
	if err != nil {
		return TokenResponse{}, apperrors.NewInternalError(err)
	}

	id, err := utils.NewUUIDv7()
	if err != nil {
		return TokenResponse{}, apperrors.NewInternalError(err)
	}

	created, err := s.users.Create(ctx, user.User{
		BaseModel:    utils.BaseModel{ID: id},
		Email:        req.Email,
		PasswordHash: hash,
	})
	if err != nil {
		if errors.Is(err, user.ErrEmailAlreadyExists) {
			return TokenResponse{}, apperrors.NewConflictError("an account with this email already exists")
		}
		return TokenResponse{}, apperrors.NewInternalError(err)
	}

	return s.issueTokens(ctx, created.ID, client)
}

func (s *service) Login(ctx context.Context, req CredentialsRequest, client ClientInfo) (TokenResponse, error) {
	u, err := s.users.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, user.ErrNotFound) {
			return TokenResponse{}, apperrors.NewUnauthorizedError("invalid email or password")
		}
		return TokenResponse{}, apperrors.NewInternalError(err)
	}

	if err := security.ComparePassword(u.PasswordHash, req.Password); err != nil {
		return TokenResponse{}, apperrors.NewUnauthorizedError("invalid email or password")
	}

	return s.issueTokens(ctx, u.ID, client)
}

func (s *service) Refresh(ctx context.Context, refreshToken string, client ClientInfo) (TokenResponse, error) {
	now := time.Now().UTC()
	old, err := s.sessions.GetByRefreshTokenHash(ctx, security.HashToken(refreshToken))
	if err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			return TokenResponse{}, apperrors.NewUnauthorizedError("invalid refresh token")
		}
		return TokenResponse{}, apperrors.NewInternalError(err)
	}

	if old.IsRevoked() || old.IsExpired(now) {
		return TokenResponse{}, apperrors.NewUnauthorizedError("invalid refresh token")
	}

	var tokens TokenResponse
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		newRefresh, err := security.NewOpaqueToken()
		if err != nil {
			return apperrors.NewInternalError(err)
		}

		sessionID, err := utils.NewUUIDv7()
		if err != nil {
			return apperrors.NewInternalError(err)
		}

		accessToken, err := s.jwt.IssueAccessToken(old.UserID)
		if err != nil {
			return apperrors.NewInternalError(err)
		}

		created, err := s.sessions.Create(txCtx, Session{
			ID:               sessionID,
			UserID:           old.UserID,
			RefreshTokenHash: security.HashToken(newRefresh),
			UserAgent:        optionalString(client.UserAgent),
			IPAddress:        optionalString(client.IPAddress),
			ExpiresAt:        now.Add(s.cfg.RefreshTokenTTL),
		})
		if err != nil {
			return apperrors.NewInternalError(err)
		}

		if _, err := s.sessions.MarkReplaced(txCtx, old.ID, created.ID); err != nil {
			return apperrors.NewInternalError(err)
		}

		tokens = TokenResponse{
			AccessToken:           accessToken,
			RefreshToken:          newRefresh,
			AccessTokenExpiresIn:  int64(s.cfg.AccessTokenTTL.Seconds()),
			RefreshTokenExpiresIn: int64(s.cfg.RefreshTokenTTL.Seconds()),
		}
		return nil
	})
	if err != nil {
		return TokenResponse{}, err
	}

	return tokens, nil
}

func (s *service) Logout(ctx context.Context, refreshToken string) error {
	session, err := s.sessions.GetByRefreshTokenHash(ctx, security.HashToken(refreshToken))
	if err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			return nil
		}
		return apperrors.NewInternalError(err)
	}

	if session.IsRevoked() {
		return nil
	}

	if _, err := s.sessions.Revoke(ctx, session.ID); err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			return nil
		}
		return apperrors.NewInternalError(err)
	}

	return nil
}

func (s *service) ForgotPassword(ctx context.Context, email string) error {
	u, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, user.ErrNotFound) {
			return nil
		}
		return apperrors.NewInternalError(err)
	}

	rawToken, err := security.NewOpaqueToken()
	if err != nil {
		return apperrors.NewInternalError(err)
	}

	id, err := utils.NewUUIDv7()
	if err != nil {
		return apperrors.NewInternalError(err)
	}

	expiresAt := time.Now().UTC().Add(s.authCfg.PasswordResetTokenTTL)
	if _, err := s.resetTokens.Create(ctx, PasswordResetToken{
		ID:        id,
		UserID:    u.ID,
		TokenHash: security.HashToken(rawToken),
		ExpiresAt: expiresAt,
	}); err != nil {
		return apperrors.NewInternalError(err)
	}

	resetURL := fmt.Sprintf("%s/reset-password?token=%s", s.frontendURL, rawToken)
	s.log.Info(
		"password reset link generated",
		slog.String("email", u.Email),
		slog.String("reset_url", resetURL),
		slog.Time("expires_at", expiresAt),
	)

	return nil
}

func (s *service) ResetPassword(ctx context.Context, req ResetPasswordRequest) error {
	now := time.Now().UTC()
	token, err := s.resetTokens.GetByTokenHash(ctx, security.HashToken(req.Token))
	if err != nil {
		if errors.Is(err, ErrResetTokenNotFound) {
			return apperrors.NewBadRequestError("invalid or expired reset token")
		}
		return apperrors.NewInternalError(err)
	}

	if token.IsUsed() || token.IsExpired(now) {
		return apperrors.NewBadRequestError("invalid or expired reset token")
	}

	hash, err := security.HashPassword(req.Password)
	if err != nil {
		return apperrors.NewInternalError(err)
	}

	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.resetTokens.MarkUsed(txCtx, token.ID); err != nil {
			if errors.Is(err, ErrResetTokenNotFound) {
				return apperrors.NewBadRequestError("invalid or expired reset token")
			}
			return apperrors.NewInternalError(err)
		}

		if _, err := s.users.Update(txCtx, token.UserID, user.UpdateParams{
			PasswordHash: &hash,
		}); err != nil {
			if errors.Is(err, user.ErrNotFound) {
				return apperrors.NewBadRequestError("invalid or expired reset token")
			}
			return apperrors.NewInternalError(err)
		}

		if err := s.sessions.RevokeAllForUser(txCtx, token.UserID); err != nil {
			return apperrors.NewInternalError(err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *service) ChangePassword(ctx context.Context, userID string, req ChangePasswordRequest) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return apperrors.NewUnauthorizedError("invalid or expired access token")
	}

	u, err := s.users.GetByID(ctx, uid)
	if err != nil {
		if errors.Is(err, user.ErrNotFound) {
			return apperrors.NewUnauthorizedError("invalid or expired access token")
		}
		return apperrors.NewInternalError(err)
	}

	if err := security.ComparePassword(u.PasswordHash, req.CurrentPassword); err != nil {
		return apperrors.NewUnauthorizedError("invalid current password")
	}

	hash, err := security.HashPassword(req.NewPassword)
	if err != nil {
		return apperrors.NewInternalError(err)
	}

	return s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.users.Update(txCtx, uid, user.UpdateParams{
			PasswordHash: &hash,
		}); err != nil {
			if errors.Is(err, user.ErrNotFound) {
				return apperrors.NewUnauthorizedError("invalid or expired access token")
			}
			return apperrors.NewInternalError(err)
		}

		if err := s.sessions.RevokeAllForUser(txCtx, uid); err != nil {
			return apperrors.NewInternalError(err)
		}

		return nil
	})
}

func (s *service) ListSessions(ctx context.Context, userID string) ([]SessionResponse, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, apperrors.NewUnauthorizedError("invalid or expired access token")
	}

	sessions, err := s.sessions.ListByUserID(ctx, uid)
	if err != nil {
		return nil, apperrors.NewInternalError(err)
	}

	return ToSessionResponseList(sessions), nil
}

func (s *service) RevokeSession(ctx context.Context, userID, sessionID string) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return apperrors.NewUnauthorizedError("invalid or expired access token")
	}

	sid, err := uuid.Parse(sessionID)
	if err != nil {
		return apperrors.NewNotFoundError("session not found")
	}

	session, err := s.sessions.GetByID(ctx, sid)
	if err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			return apperrors.NewNotFoundError("session not found")
		}
		return apperrors.NewInternalError(err)
	}

	if session.UserID != uid {
		return apperrors.NewNotFoundError("session not found")
	}

	if session.IsRevoked() {
		return nil
	}

	if _, err := s.sessions.Revoke(ctx, sid); err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			return nil
		}
		return apperrors.NewInternalError(err)
	}

	return nil
}

func (s *service) Me(ctx context.Context, userID string) (user.Response, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return user.Response{}, apperrors.NewUnauthorizedError("invalid or expired access token")
	}

	u, err := s.users.GetByID(ctx, uid)
	if err != nil {
		if errors.Is(err, user.ErrNotFound) {
			return user.Response{}, apperrors.NewNotFoundError("user not found")
		}
		return user.Response{}, apperrors.NewInternalError(err)
	}

	return user.ToResponse(u), nil
}

func (s *service) issueTokens(ctx context.Context, userID uuid.UUID, client ClientInfo) (TokenResponse, error) {
	refreshToken, err := security.NewOpaqueToken()
	if err != nil {
		return TokenResponse{}, apperrors.NewInternalError(err)
	}

	sessionID, err := utils.NewUUIDv7()
	if err != nil {
		return TokenResponse{}, apperrors.NewInternalError(err)
	}

	accessToken, err := s.jwt.IssueAccessToken(userID)
	if err != nil {
		return TokenResponse{}, apperrors.NewInternalError(err)
	}

	now := time.Now().UTC()
	if _, err := s.sessions.Create(ctx, Session{
		ID:               sessionID,
		UserID:           userID,
		RefreshTokenHash: security.HashToken(refreshToken),
		UserAgent:        optionalString(client.UserAgent),
		IPAddress:        optionalString(client.IPAddress),
		ExpiresAt:        now.Add(s.cfg.RefreshTokenTTL),
	}); err != nil {
		return TokenResponse{}, apperrors.NewInternalError(err)
	}

	return TokenResponse{
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		AccessTokenExpiresIn:  int64(s.cfg.AccessTokenTTL.Seconds()),
		RefreshTokenExpiresIn: int64(s.cfg.RefreshTokenTTL.Seconds()),
	}, nil
}

func (s *service) ensureEmailAvailable(ctx context.Context, email string) error {
	_, err := s.users.GetByEmail(ctx, email)
	switch {
	case err == nil:
		return apperrors.NewConflictError("an account with this email already exists")
	case errors.Is(err, user.ErrNotFound):
		return nil
	default:
		return apperrors.NewInternalError(err)
	}
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
