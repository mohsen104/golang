package security

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// AccessClaims is the JWT payload for access tokens. The authenticated
// user id is carried in the standard Subject ("sub") claim.
type AccessClaims struct {
	jwt.RegisteredClaims
}

// JWTManager issues and validates stateless access tokens.
type JWTManager struct {
	secret []byte
	issuer string
	ttl    time.Duration
}

// NewJWTManager creates a JWTManager with the given signing secret, issuer,
// and access-token lifetime.
func NewJWTManager(secret, issuer string, accessTTL time.Duration) *JWTManager {
	return &JWTManager{
		secret: []byte(secret),
		issuer: issuer,
		ttl:    accessTTL,
	}
}

// IssueAccessToken creates a signed JWT for the given user id.
func (m *JWTManager) IssueAccessToken(userID uuid.UUID) (string, error) {
	now := time.Now().UTC()
	claims := AccessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    m.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("security: failed to sign access token: %w", err)
	}
	return signed, nil
}

// ParseAccessToken validates the JWT signature and expiration, then returns
// the authenticated user id from the subject claim.
func (m *JWTManager) ParseAccessToken(tokenString string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&AccessClaims{},
		func(t *jwt.Token) (interface{}, error) {
			if t.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("security: unexpected signing method: %v", t.Header["alg"])
			}
			return m.secret, nil
		},
		jwt.WithIssuer(m.issuer),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("security: invalid access token: %w", err)
	}

	claims, ok := token.Claims.(*AccessClaims)
	if !ok || !token.Valid {
		return uuid.UUID{}, fmt.Errorf("security: invalid access token claims")
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("security: invalid subject claim: %w", err)
	}

	return userID, nil
}

// AccessTokenTTL returns the configured access-token lifetime.
func (m *JWTManager) AccessTokenTTL() time.Duration {
	return m.ttl
}
