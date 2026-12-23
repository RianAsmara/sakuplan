package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestSessionsHTTPFlow(t *testing.T) {
	server, _ := newTestServer()
	first := registerTestUser(t, server, "sessions@example.com")
	other := registerTestUser(t, server, "other@example.com")
	resp, body := requestJSON(t, server.App(), http.MethodPost, "/v1/auth/login", "", map[string]any{"email": "sessions@example.com", "password": "strong-password"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status=%d body=%s", resp.StatusCode, body)
	}

	list := func(token string) []sessionResponse {
		t.Helper()
		listResp, listBody := requestJSON(t, server.App(), http.MethodGet, "/v1/sessions", token, nil)
		if listResp.StatusCode != http.StatusOK {
			t.Fatalf("list status=%d body=%s", listResp.StatusCode, listBody)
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
	if resp, body = requestJSON(t, server.App(), http.MethodDelete, path, other, nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("another user's session: status=%d body=%s", resp.StatusCode, body)
	}
	if resp, body = requestJSON(t, server.App(), http.MethodDelete, path, first, nil); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("revoke status=%d body=%s", resp.StatusCode, body)
	}
	if sessions = list(first); len(sessions) != 1 || !sessions[0].Current {
		t.Fatalf("expected only the current session, got %+v", sessions)
	}
	if resp, body = requestJSON(t, server.App(), http.MethodGet, "/v1/sessions", "", nil); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated: status=%d body=%s", resp.StatusCode, body)
	}
}
