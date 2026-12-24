package httpapi

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func proxiesAt(t *testing.T, trusted ...string) ProxyConfig {
	t.Helper()
	out := ProxyConfig{Header: fiber.HeaderXForwardedFor}
	for _, cidr := range trusted {
		out.Trusted = append(out.Trusted, netip.MustParsePrefix(cidr))
	}
	return out
}

func TestLoginLimitBehindAProxy(t *testing.T) {
	const client = "203.0.113.7"
	// app.Test connects from 0.0.0.0, so that address plays the nearest proxy.
	proxies := []string{"0.0.0.0/32", "10.0.0.0/8"}
	cases := []struct {
		name    string
		trusted []string
		header  func(spoofed string) []string // one item per header line
		other   []string                      // another client, when it must not share the limit
	}{
		{"one trusted proxy", proxies, func(string) []string { return []string{client} }, []string{"203.0.113.8"}},
		{"two trusted proxies", proxies, func(string) []string { return []string{client + ", 10.1.2.3"} }, []string{"203.0.113.8, 10.1.2.3"}},
		{"an entry in front", proxies, func(s string) []string { return []string{s + ", " + client} }, []string{"203.0.113.8"}},
		{"the proxy adds a line of its own", proxies, func(s string) []string { return []string{s, client} }, []string{client, "203.0.113.8"}},
		{"two lines through two proxies", proxies, func(s string) []string { return []string{s + ", " + client, "10.1.2.3"} }, []string{client + ", 203.0.113.8", "10.1.2.3"}},
		{"the proxy adds a port", proxies, func(s string) []string { return []string{s + ", " + client + ":" + s[len(s)-1:] + "000"} }, []string{"203.0.113.8:1000"}},
		{"an unreadable entry ends the walk", proxies, func(s string) []string { return []string{s + ", unknown"} }, nil},
		{"no trusted proxy", nil, func(s string) []string { return []string{s} }, nil},
		{"a peer that is not the trusted proxy", []string{"10.0.0.0/8"}, func(s string) []string { return []string{s, s} }, nil},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			server, _ := newProxiedTestServer(proxiesAt(t, tt.trusted...))
			registerTestUser(t, server, "proxied@example.com")
			login := func(lines []string, password string) int {
				t.Helper()
				req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/auth/login", strings.NewReader(`{"email":"proxied@example.com","password":"`+password+`"}`))
				req.Header.Set("Content-Type", "application/json")
				req.Header[fiber.HeaderXForwardedFor] = lines
				resp, err := server.App().Test(req)
				if err != nil {
					t.Fatal(err)
				}
				_ = resp.Body.Close()
				return resp.StatusCode
			}
			for i := range 5 {
				if got := login(tt.header(fmt.Sprintf("198.51.100.%d", i+1)), "wrong"); got != http.StatusUnauthorized {
					t.Fatalf("attempt %d: status=%d", i+1, got)
				}
			}
			if got := login(tt.header("198.51.100.9"), "strong-password"); got != http.StatusTooManyRequests {
				t.Errorf("the guessing client: status=%d, want 429", got)
			}
			if tt.other != nil {
				if got := login(tt.other, "strong-password"); got != http.StatusOK {
					t.Errorf("another client: status=%d, want 200", got)
				}
			}
		})
	}
}

// Fiber reuses a connection's buffers, so an address kept from one request
// changes with the next. Requests of other clients in between must not free a
// guessing client from its limit of 100 across emails, nor use up theirs.
func TestAddressLimitOverReusedConnections(t *testing.T) {
	server, _ := newProxiedTestServer(proxiesAt(t, "127.0.0.1/32"))
	listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	stopped := make(chan error, 1)
	go func() { stopped <- server.App().Listener(listener, fiber.ListenConfig{DisableStartupMessage: true}) }()
	t.Cleanup(func() {
		if err := server.App().Shutdown(); err != nil {
			t.Error(err)
		}
		if err := <-stopped; err != nil {
			t.Error(err)
		}
	})

	client := &http.Client{Transport: &http.Transport{MaxConnsPerHost: 1}} // everything over one connection
	defer client.CloseIdleConnections()
	login := func(address string, i int) int {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+listener.Addr().String()+"/v1/auth/login", strings.NewReader(fmt.Sprintf(`{"email":"guess%d@example.com","password":"wrong"}`, i)))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(fiber.HeaderXForwardedFor, address)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	for i := range 100 {
		if got := login("203.0.113.107", i); got != http.StatusUnauthorized {
			t.Fatalf("attempt %d: status=%d, want 401", i+1, got)
		}
		if got := login(fmt.Sprintf("203.0.114.%d", 100+i), i); got != http.StatusUnauthorized {
			t.Fatalf("another client after %d attempts: status=%d, want 401", i+1, got)
		}
	}
	if got := login("203.0.113.107", 100); got != http.StatusTooManyRequests {
		t.Errorf("attempt 101: status=%d, want 429", got)
	}
}
