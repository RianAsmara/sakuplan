package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/domain"
)

func TestAccountDeletionHTTPFlow(t *testing.T) {
	server, _ := newTestServer()
	token := registerTestUser(t, server, "deletion@example.com")
	const path = "/v1/me/deletion"

	status, body := requestStatus(t, server.App(), http.MethodPost, path, token, map[string]any{"confirmation": "hapus"})
	if status != http.StatusBadRequest {
		t.Fatalf("wrong confirmation: status=%d body=%s", status, body)
	}
	status, body = requestStatus(t, server.App(), http.MethodPost, path, token, map[string]any{"confirmation": "HAPUS"})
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
	status, body = requestStatus(t, server.App(), http.MethodPost, path, token, map[string]any{"confirmation": "HAPUS"})
	if status != http.StatusForbidden {
		t.Fatalf("repeated request: status=%d body=%s", status, body)
	}
	status, body = requestStatus(t, server.App(), http.MethodPost, "/v1/auth/login", "", map[string]any{"email": "deletion@example.com", "password": "strong-password"})
	if status != http.StatusForbidden {
		t.Fatalf("login while pending: status=%d body=%s", status, body)
	}
}
