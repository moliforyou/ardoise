package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiter_ClientIP(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {})
	send := func(h http.Handler, header, value string) int {
		req := httptest.NewRequest("POST", "/api/auth/login", nil)
		req.RemoteAddr = "203.0.113.7:4000"
		if header != "" {
			req.Header.Set(header, value)
		}
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		return rr.Code
	}

	t.Run("ignores X-Forwarded-For from the client", func(t *testing.T) {
		h := NewRateLimiter(2, time.Minute, "").Middleware(ok)
		codes := []int{
			send(h, "X-Forwarded-For", "127.0.0.1"),
			send(h, "X-Forwarded-For", "198.51.100.1"),
			send(h, "X-Forwarded-For", "198.51.100.2"),
		}
		if codes[2] != http.StatusTooManyRequests {
			t.Errorf("spoofed X-Forwarded-For escaped the limit: %v", codes)
		}
	})

	t.Run("keys on the configured proxy header", func(t *testing.T) {
		h := NewRateLimiter(1, time.Minute, "Fly-Client-IP").Middleware(ok)
		if send(h, "Fly-Client-IP", "198.51.100.1") != http.StatusOK || send(h, "Fly-Client-IP", "198.51.100.2") != http.StatusOK {
			t.Error("distinct clients behind the proxy shared one bucket")
		}
		if send(h, "Fly-Client-IP", "198.51.100.1") != http.StatusTooManyRequests {
			t.Error("a repeat client was not limited")
		}
	})
}
