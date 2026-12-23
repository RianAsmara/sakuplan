package httpapi

import (
	"net/http"
	"strings"
	"testing"
)

func TestLoginLimitHTTPFlow(t *testing.T) {
	server, _ := newTestServer()
	registerTestUser(t, server, "known@example.com")
	for _, email := range []string{"known@example.com", "unknown@example.com"} {
		for range 5 {
			if status, body := requestStatus(t, server.App(), http.MethodPost, "/v1/auth/login", "", map[string]any{"email": email, "password": "wrong"}); status != http.StatusUnauthorized {
				t.Fatalf("%s: status=%d body=%s", email, status, body)
			}
		}
		status, body := requestStatus(t, server.App(), http.MethodPost, "/v1/auth/login", "", map[string]any{"email": email, "password": "strong-password"})
		if status != http.StatusTooManyRequests || !strings.Contains(string(body), `"RATE_LIMITED"`) {
			t.Fatalf("%s: status=%d body=%s", email, status, body)
		}
	}
}
