package hmac

import (
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"ardoise/apps/backend/internal/core/application"
	"ardoise/apps/backend/internal/core/domain"
)

const tokenTTL = 24 * time.Hour

// Authenticator issues and verifies HS256 JWTs signed with a shared secret.
type Authenticator struct {
	secret []byte
}

var (
	_ application.Authenticator = (*Authenticator)(nil)
	_ application.TokenIssuer   = (*Authenticator)(nil)
)

func New(secret []byte) *Authenticator {
	return &Authenticator{secret: secret}
}

func (a *Authenticator) Issue(userID domain.UserID) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": string(userID),
		"exp": time.Now().Add(tokenTTL).Unix(),
	}).SignedString(a.secret)
}

func (a *Authenticator) Authenticate(_ context.Context, token string) (domain.UserID, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return a.secret, nil },
		jwt.WithValidMethods([]string{"HS256", "HS384", "HS512"}),
	)
	if err != nil || claims.Subject == "" {
		return "", domain.ErrUnauthorized
	}
	// Tokens issued before usernames were lower-cased carry mixed-case subjects.
	return domain.UserID(domain.NormalizeUsername(claims.Subject)), nil
}
