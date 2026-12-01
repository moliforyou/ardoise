package hmac_test

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"ardoise/apps/backend/internal/core/infrastructure/auth/hmac"
)

func TestAuthenticator(t *testing.T) {
	secret := []byte("test-secret")
	auth := hmac.New(secret)
	ctx := context.Background()

	t.Run("round-trips an issued token", func(t *testing.T) {
		token, err := auth.Issue("user-123")
		if err != nil {
			t.Fatalf("issue: %v", err)
		}
		id, err := auth.Authenticate(ctx, token)
		if err != nil || id != "user-123" {
			t.Fatalf("got %q, %v; want user-123", id, err)
		}
	})

	t.Run("lower-cases mixed-case subjects", func(t *testing.T) {
		token, _ := auth.Issue("Alice")
		if id, _ := auth.Authenticate(ctx, token); id != "alice" {
			t.Errorf("got %q, want alice", id)
		}
	})

	sign := func(method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
		s, err := jwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatalf("sign: %v", err)
		}
		return s
	}
	valid := jwt.MapClaims{"sub": "alice", "exp": time.Now().Add(time.Hour).Unix()}

	rejected := map[string]string{
		"wrong secret":  sign(jwt.SigningMethodHS256, []byte("other"), valid),
		"malformed":     "not.a.token",
		"alg none":      sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid),
		"expired":       sign(jwt.SigningMethodHS256, secret, jwt.MapClaims{"sub": "alice", "exp": time.Now().Add(-time.Hour).Unix()}),
		"empty subject": sign(jwt.SigningMethodHS256, secret, jwt.MapClaims{"exp": time.Now().Add(time.Hour).Unix()}),
	}
	for name, token := range rejected {
		t.Run("rejects "+name, func(t *testing.T) {
			if _, err := auth.Authenticate(ctx, token); err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}
