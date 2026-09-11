package auth

import "time"

// CredentialsRequest is the payload for register and login.
type CredentialsRequest struct {
	Email    string `json:"email" validate:"required,email" example:"user@example.com"`
	Password string `json:"password" validate:"required,min=8,max=72" example:"Str0ngP@ssword!"`
} //	@name	CredentialsRequest

// RefreshRequest is the payload for refresh and logout.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required" example:"opaque-refresh-token"`
} //	@name	RefreshRequest

// ForgotPasswordRequest is the payload for forgot-password.
type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email" example:"user@example.com"`
} //	@name	ForgotPasswordRequest

// ResetPasswordRequest is the payload for reset-password.
type ResetPasswordRequest struct {
	Token    string `json:"token" validate:"required" example:"opaque-reset-token"`
	Password string `json:"password" validate:"required,min=8,max=72" example:"NewStr0ngP@ssword!"`
} //	@name	ResetPasswordRequest

// ChangePasswordRequest is the payload for change-password.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required,min=8,max=72" example:"OldStr0ngP@ssword!"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=72" example:"NewStr0ngP@ssword!"`
} //	@name	ChangePasswordRequest

// TokenResponse is returned by register, login, and refresh.
type TokenResponse struct {
	AccessToken           string `json:"access_token"`
	RefreshToken          string `json:"refresh_token"`
	AccessTokenExpiresIn  int64  `json:"access_token_expires_in"`
	RefreshTokenExpiresIn int64  `json:"refresh_token_expires_in"`
} //	@name	TokenResponse

// SessionResponse is the safe public representation of a Session.
type SessionResponse struct {
	ID        string     `json:"id"`
	UserAgent *string    `json:"user_agent"`
	IPAddress *string    `json:"ip_address"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at"`
	CreatedAt time.Time  `json:"created_at"`
} //	@name	SessionResponse

// ToSessionResponse converts a domain Session into its safe API representation.
func ToSessionResponse(s Session) SessionResponse {
	return SessionResponse{
		ID:        s.ID.String(),
		UserAgent: s.UserAgent,
		IPAddress: s.IPAddress,
		ExpiresAt: s.ExpiresAt,
		RevokedAt: s.RevokedAt,
		CreatedAt: s.CreatedAt,
	}
}

// ToSessionResponseList converts a slice of Sessions into API responses.
func ToSessionResponseList(sessions []Session) []SessionResponse {
	out := make([]SessionResponse, 0, len(sessions))
	for _, s := range sessions {
		out = append(out, ToSessionResponse(s))
	}
	return out
}
