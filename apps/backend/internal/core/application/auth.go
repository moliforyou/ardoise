package application

import (
	"context"

	"ardoise/apps/backend/internal/core/domain"
)

// Authenticator verifies a bearer token and returns the caller's identity.
type Authenticator interface {
	Authenticate(ctx context.Context, token string) (domain.UserID, error)
}

// TokenIssuer mints the bearer token a user presents to an Authenticator.
type TokenIssuer interface {
	Issue(userID domain.UserID) (string, error)
}
