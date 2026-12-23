package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

// app.Test connects from 0.0.0.0, so that address plays the reverse proxy.
const testPeer = "0.0.0.0"

func TestLoginLimitBehindAProxy(t *testing.T) {
	login := func(t *testing.T, server *Server, forwardedFor, password string) int {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(`{"email":"proxied@example.com","password":"`+password+`"}`))
		req.Header.Set("Content-Type", "application/json")
		if forwardedFor != "" {
			req.Header.Set(fiber.HeaderXForwardedFor, forwardedFor)
		}
		resp, err := server.App().Test(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	// exhaust uses up the five attempts of one client, naming itself anew each time.
	exhaust := func(t *testing.T, server *Server, forwardedFor func(i int) string) {
		t.Helper()
		for i := range 5 {
			if got := login(t, server, forwardedFor(i), "wrong"); got != http.StatusUnauthorized {
				t.Fatalf("attempt %d: status=%d", i+1, got)
			}
		}
	}
	spoofed := []string{"198.51.100.1", "198.51.100.2", "198.51.100.3", "198.51.100.4", "198.51.100.5"}
	forwarded := ProxyConfig{Trusted: []string{testPeer}, Header: fiber.HeaderXForwardedFor}

	t.Run("two clients behind a trusted proxy have separate limits", func(t *testing.T) {
		server, _ := newProxiedTestServer(forwarded)
		registerTestUser(t, server, "proxied@example.com")
		exhaust(t, server, func(int) string { return "203.0.113.7" })
		if got := login(t, server, "203.0.113.7", "strong-password"); got != http.StatusTooManyRequests {
			t.Errorf("the guessing client: status=%d, want 429", got)
		}
		if got := login(t, server, "203.0.113.8", "strong-password"); got != http.StatusOK {
			t.Errorf("the other client: status=%d, want 200", got)
		}
	})
	t.Run("a client cannot put addresses in front of the one its proxy adds", func(t *testing.T) {
		server, _ := newProxiedTestServer(forwarded)
		registerTestUser(t, server, "proxied@example.com")
		exhaust(t, server, func(i int) string { return spoofed[i] + ", 203.0.113.7" })
		if got := login(t, server, "198.51.100.9, 203.0.113.7", "strong-password"); got != http.StatusTooManyRequests {
			t.Errorf("status=%d, want 429", got)
		}
	})
	for name, proxies := range map[string]ProxyConfig{
		"no proxy is trusted by default":       {},
		"a header without a trusted proxy":     {Header: fiber.HeaderXForwardedFor},
		"a peer that is not the trusted proxy": {Trusted: []string{"10.0.0.1", "192.168.0.0/16"}, Header: fiber.HeaderXForwardedFor},
	} {
		t.Run(name, func(t *testing.T) {
			server, _ := newProxiedTestServer(proxies)
			registerTestUser(t, server, "proxied@example.com")
			exhaust(t, server, func(i int) string { return spoofed[i] })
			if got := login(t, server, "198.51.100.9", "strong-password"); got != http.StatusTooManyRequests {
				t.Errorf("a spoofed address got a fresh limit: status=%d, want 429", got)
			}
		})
	}
}
