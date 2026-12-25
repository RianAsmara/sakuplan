package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

func TestGoogleSignInHTTPFlow(t *testing.T) {
	server, fixtures := newTestServer()
	google := fixtures.Google
	google.Tokens = map[string]ports.GoogleIdentity{
		"new": {Subject: "g-1", Email: "baru@gmail.com", EmailVerified: true, Name: "Baru"},
		"old": {Subject: "g-2", Email: "lama@gmail.com", EmailVerified: true},
		"odd": {Subject: "g-3", Email: "x@example.com"},
	}
	try := func(body map[string]string, status int, code string) map[string]any {
		t.Helper()
		res, raw := requestJSON(t, server.App(), http.MethodPost, "/v1/auth/google", "", body)
		var out map[string]any
		_ = json.Unmarshal(raw, &out)
		got := ""
		if e, ok := out["error"].(map[string]any); ok {
			got, _ = e["code"].(string)
		}
		if res.StatusCode != status || got != code {
			t.Fatalf("%v: %d %s, want %d %s", body, res.StatusCode, raw, status, code)
		}
		return out
	}
	if res, raw := requestJSON(t, server.App(), http.MethodPost, "/v1/auth/google/challenge", "", nil); res.StatusCode != http.StatusOK || string(raw) != `{"client_id":"client","nonce":"nonce"}` {
		t.Fatalf("challenge: %d %s", res.StatusCode, raw)
	}
	if res, raw := requestJSON(t, server.App(), http.MethodPost, "/v1/auth/register", "", map[string]string{"email": "lama@gmail.com", "password": "strong-password", "display_name": "L", "accepted_terms_version": "1", "accepted_privacy_version": "1"}); res.StatusCode != http.StatusCreated {
		t.Fatalf("register: %d %s", res.StatusCode, raw)
	}
	try(map[string]string{}, 400, "INVALID_REQUEST")
	try(map[string]string{"id_token": "bad"}, 401, "GOOGLE_TOKEN_INVALID")
	try(map[string]string{"id_token": "odd"}, 403, "FORBIDDEN")
	try(map[string]string{"id_token": "new"}, 409, "GOOGLE_CONSENT_REQUIRED")
	user := try(map[string]string{"id_token": "new", "accepted_terms_version": "1", "accepted_privacy_version": "1"}, 201, "")["user"].(map[string]any)
	if user["has_password"] != false || user["email"] != "baru@gmail.com" {
		t.Fatalf("user %v", user)
	}
	try(map[string]string{"id_token": "old"}, 409, "GOOGLE_LINK_REQUIRED")
	try(map[string]string{"id_token": "old", "password": "wrong"}, 401, "UNAUTHORIZED")
	if user = try(map[string]string{"id_token": "old", "password": "strong-password"}, 200, "")["user"].(map[string]any); user["has_password"] != true {
		t.Fatalf("user %v", user)
	}
	google.Tokens["another"] = ports.GoogleIdentity{Subject: "g-9", Email: "lama@gmail.com", EmailVerified: true}
	try(map[string]string{"id_token": "another"}, 409, "GOOGLE_OTHER_ACCOUNT")
	google.Err = errors.Join(domain.ErrGoogleUnavailable, errors.New("https://internal"))
	try(map[string]string{"id_token": "new"}, 503, "GOOGLE_UNAVAILABLE")
}
