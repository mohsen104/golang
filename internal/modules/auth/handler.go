package auth

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/my-golang/internal/modules/audit"
	"github.com/yourorg/my-golang/internal/platform/middleware"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/response"
)

// Handler serves HTTP requests for the Auth feature.
type Handler struct {
	service Service
}

// NewHandler creates a new auth Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// Register godoc
//
//	@Summary		Register
//	@Description	Creates a new account and returns access and refresh tokens.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		CredentialsRequest	true	"Credentials"
//	@Success		201		{object}	response.Envelope{data=TokenResponse}
//	@Failure		400		{object}	response.Envelope
//	@Failure		409		{object}	response.Envelope
//	@Router			/auth/register [post]
func (h *Handler) Register(c *gin.Context) {
	var req CredentialsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateCredentialsRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	tokens, err := h.service.Register(withAuditMeta(c), req, clientInfoFromRequest(c))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "registered successfully", tokens)
}

// Login godoc
//
//	@Summary		Login
//	@Description	Authenticates a user and returns access and refresh tokens.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		CredentialsRequest	true	"Credentials"
//	@Success		200		{object}	response.Envelope{data=TokenResponse}
//	@Failure		400		{object}	response.Envelope
//	@Failure		401		{object}	response.Envelope
//	@Router			/auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var req CredentialsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateCredentialsRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	tokens, err := h.service.Login(withAuditMeta(c), req, clientInfoFromRequest(c))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "logged in successfully", tokens)
}

// Refresh godoc
//
//	@Summary		Refresh tokens
//	@Description	Rotates the refresh token and returns a new token pair.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		RefreshRequest	true	"Refresh token"
//	@Success		200		{object}	response.Envelope{data=TokenResponse}
//	@Failure		400		{object}	response.Envelope
//	@Failure		401		{object}	response.Envelope
//	@Router			/auth/refresh [post]
func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateRefreshRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	tokens, err := h.service.Refresh(withAuditMeta(c), req.RefreshToken, clientInfoFromRequest(c))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "tokens refreshed successfully", tokens)
}

// Logout godoc
//
//	@Summary		Logout
//	@Description	Revokes the current refresh-token session.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		RefreshRequest	true	"Refresh token"
//	@Success		200		{object}	response.Envelope
//	@Failure		400		{object}	response.Envelope
//	@Router			/auth/logout [post]
func (h *Handler) Logout(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateRefreshRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	if err := h.service.Logout(withAuditMeta(c), req.RefreshToken); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "logged out successfully")
}

// ForgotPassword godoc
//
//	@Summary		Forgot password
//	@Description	Starts a password-reset flow. Always returns a generic success response.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		ForgotPasswordRequest	true	"Email"
//	@Success		200		{object}	response.Envelope
//	@Failure		400		{object}	response.Envelope
//	@Router			/auth/forgot-password [post]
func (h *Handler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateForgotPasswordRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	if err := h.service.ForgotPassword(withAuditMeta(c), req.Email); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "if an account exists for this email, a password reset link has been sent")
}

// ResetPassword godoc
//
//	@Summary		Reset password
//	@Description	Resets the account password using a one-time reset token.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		ResetPasswordRequest	true	"Reset payload"
//	@Success		200		{object}	response.Envelope
//	@Failure		400		{object}	response.Envelope
//	@Router			/auth/reset-password [post]
func (h *Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateResetPasswordRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	if err := h.service.ResetPassword(withAuditMeta(c), req); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "password reset successfully")
}

// ChangePassword godoc
//
//	@Summary		Change password
//	@Description	Changes the authenticated user's password and revokes all sessions.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		ChangePasswordRequest	true	"Password change payload"
//	@Success		200		{object}	response.Envelope
//	@Failure		400		{object}	response.Envelope
//	@Failure		401		{object}	response.Envelope
//	@Router			/auth/change-password [post]
func (h *Handler) ChangePassword(c *gin.Context) {
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid request body"))
		return
	}

	if err := ValidateChangePasswordRequest(req); err != nil {
		response.Error(c, err)
		return
	}

	if err := h.service.ChangePassword(c.Request.Context(), c.GetString(middleware.ContextKeyUserID), req); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "password changed successfully")
}

// ListSessions godoc
//
//	@Summary		List sessions
//	@Description	Returns the authenticated user's refresh-token sessions.
//	@Tags			auth
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	response.Envelope{data=[]SessionResponse}
//	@Failure		401	{object}	response.Envelope
//	@Router			/auth/sessions [get]
func (h *Handler) ListSessions(c *gin.Context) {
	sessions, err := h.service.ListSessions(c.Request.Context(), c.GetString(middleware.ContextKeyUserID))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "sessions retrieved successfully", sessions)
}

// RevokeSession godoc
//
//	@Summary		Revoke session
//	@Description	Revokes one of the authenticated user's refresh-token sessions.
//	@Tags			auth
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"Session ID"
//	@Success		200	{object}	response.Envelope
//	@Failure		401	{object}	response.Envelope
//	@Failure		404	{object}	response.Envelope
//	@Router			/auth/sessions/{id} [delete]
func (h *Handler) RevokeSession(c *gin.Context) {
	if err := h.service.RevokeSession(c.Request.Context(), c.GetString(middleware.ContextKeyUserID), c.Param("id")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "session revoked successfully")
}

// Me godoc
//
//	@Summary		Current user
//	@Description	Returns the currently authenticated user.
//	@Tags			auth
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	response.Envelope{data=user.Response}
//	@Failure		401	{object}	response.Envelope
//	@Failure		404	{object}	response.Envelope
//	@Router			/auth/me [get]
func (h *Handler) Me(c *gin.Context) {
	me, err := h.service.Me(c.Request.Context(), c.GetString(middleware.ContextKeyUserID))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "user retrieved successfully", me)
}

func clientInfoFromRequest(c *gin.Context) ClientInfo {
	return ClientInfo{
		UserAgent: c.Request.UserAgent(),
		IPAddress: c.ClientIP(),
	}
}

func withAuditMeta(c *gin.Context) context.Context {
	return audit.WithRequestMeta(c.Request.Context(), audit.MetaFromGin(c))
}
