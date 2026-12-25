package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/domain"
)

func TestAccountDeletionHTTPFlow(t *testing.T) {
	server, _ := newTestServer()
	token := registerTestUser(t, server, "deletion@example.com")
	const path = "/v1/me/deletion"

	status, body := requestStatus(t, server.App(), http.MethodPost, path, token, map[string]any{"confirmation": "hapus", "password": "strong-password"})
	if status != http.StatusBadRequest {
		t.Fatalf("wrong confirmation: status=%d body=%s", status, body)
	}
	status, body = requestStatus(t, server.App(), http.MethodPost, path, token, map[string]any{"confirmation": "HAPUS", "password": "strong-password"})
	if status != http.StatusAccepted {
		t.Fatalf("status=%d body=%s", status, body)
	}
	var got accountDeletionResponse
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 8, 23, 4, 0, 0, 0, time.UTC); got.Status != domain.UserStatusDeletionPending || !got.ScheduledFor.Equal(want) {
		t.Fatalf("unexpected response: %+v", got)
	}
	status, body = requestStatus(t, server.App(), http.MethodPost, path, token, map[string]any{"confirmation": "HAPUS", "password": "strong-password"})
	if status != http.StatusForbidden {
		t.Fatalf("repeated request: status=%d body=%s", status, body)
	}
	status, body = requestStatus(t, server.App(), http.MethodPost, "/v1/auth/login", "", map[string]any{"email": "deletion@example.com", "password": "strong-password"})
	if status != http.StatusForbidden {
		t.Fatalf("login while pending: status=%d body=%s", status, body)
	}
}

func TestAccountDeletionLimitsPasswordGuesses(t *testing.T) {
	server, _ := newTestServer()
	token := registerTestUser(t, server, "guess@example.com")
	const path = "/v1/me/deletion"

	if status, body := requestStatus(t, server.App(), http.MethodPost, path, token, map[string]any{"confirmation": "HAPUS"}); status != http.StatusBadRequest {
		t.Fatalf("missing password: status=%d body=%s", status, body)
	}
	for range 5 {
		if status, body := requestStatus(t, server.App(), http.MethodPost, path, token, map[string]any{"confirmation": "HAPUS", "password": "wrong"}); status != http.StatusForbidden {
			t.Fatalf("wrong password: status=%d body=%s", status, body)
		}
	}
	status, body := requestStatus(t, server.App(), http.MethodPost, path, token, map[string]any{"confirmation": "HAPUS", "password": "strong-password"})
	if status != http.StatusTooManyRequests || !strings.Contains(string(body), `"RATE_LIMITED"`) {
		t.Fatalf("limit reached: status=%d body=%s", status, body)
	}
}

func TestStartOverHTTP(t *testing.T) {
	server, _ := newTestServer()
	token := registerTestUser(t, server, "again@example.com")
	for _, tt := range []struct {
		confirmation, password string
		want                   int
	}{
		{"HAPUS", "strong-password", http.StatusBadRequest}, {"KOSONGKAN", "", http.StatusBadRequest},
		{"KOSONGKAN", "wrong", http.StatusForbidden}, {"KOSONGKAN", "strong-password", http.StatusOK},
	} {
		status, body := requestStatus(t, server.App(), http.MethodPost, "/v1/me/start-over", token, map[string]any{"confirmation": tt.confirmation, "password": tt.password})
		if status != tt.want || status == http.StatusOK && !strings.Contains(string(body), `"onboarding_status":"pending"`) {
			t.Errorf("%+v: status=%d body=%s", tt, status, body)
		}
	}
	if status, _ := requestStatus(t, server.App(), http.MethodPost, "/v1/me/start-over", "", map[string]any{"confirmation": "KOSONGKAN", "password": "strong-password"}); status != http.StatusUnauthorized {
		t.Errorf("without a token: %d", status)
	}
	if status, _ := requestStatus(t, server.App(), http.MethodGet, "/v1/me", token, nil); status != http.StatusOK {
		t.Errorf("the session ended: %d", status)
	}
}
