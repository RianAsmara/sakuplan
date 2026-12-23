package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestSessionsHTTPFlow(t *testing.T) {
	server, _ := newTestServer()
	first := registerTestUser(t, server, "sessions@example.com")
	other := registerTestUser(t, server, "other@example.com")
	status, body := requestStatus(t, server.App(), http.MethodPost, "/v1/auth/login", "", map[string]any{"email": "sessions@example.com", "password": "strong-password"})
	if status != http.StatusOK {
		t.Fatalf("login status=%d body=%s", status, body)
	}

	list := func(token string) []sessionResponse {
		t.Helper()
		listStatus, listBody := requestStatus(t, server.App(), http.MethodGet, "/v1/sessions", token, nil)
		if listStatus != http.StatusOK {
			t.Fatalf("list status=%d body=%s", listStatus, listBody)
		}
		if strings.Contains(string(listBody), `"ip`) {
			t.Fatalf("IP addresses must not be returned: %s", listBody)
		}
		var got struct {
			Data []sessionResponse `json:"data"`
		}
		if err := json.Unmarshal(listBody, &got); err != nil {
			t.Fatal(err)
		}
		return got.Data
	}
	sessions := list(first)
	if len(sessions) != 2 || !sessions[0].Current || sessions[1].Current {
		t.Fatalf("expected two sessions, current first, got %+v", sessions)
	}

	path := "/v1/sessions/" + sessions[1].ID
	if status, body = requestStatus(t, server.App(), http.MethodDelete, path, other, nil); status != http.StatusNotFound {
		t.Fatalf("another user's session: status=%d body=%s", status, body)
	}
	if status, body = requestStatus(t, server.App(), http.MethodDelete, path, first, nil); status != http.StatusNoContent {
		t.Fatalf("revoke status=%d body=%s", status, body)
	}
	if sessions = list(first); len(sessions) != 1 || !sessions[0].Current {
		t.Fatalf("expected only the current session, got %+v", sessions)
	}
	if status, body = requestStatus(t, server.App(), http.MethodGet, "/v1/sessions", "", nil); status != http.StatusUnauthorized {
		t.Fatalf("unauthenticated: status=%d body=%s", status, body)
	}
}

func requestStatus(t *testing.T, app *fiber.App, method, path, token string, body any) (int, []byte) {
	t.Helper()
	resp, payload := requestJSON(t, app, method, path, token, body)
	defer resp.Body.Close()
	return resp.StatusCode, payload
}
