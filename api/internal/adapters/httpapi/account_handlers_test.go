package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestEditDeleteAndRestoreAccountHTTPFlow(t *testing.T) {
	server, _ := newTestServer()
	token, other := registerTestUser(t, server, "wallet@example.com"), registerTestUser(t, server, "stranger@example.com")
	status, body := requestStatus(t, server.App(), http.MethodPost, "/v1/accounts", token, map[string]any{"name": "Dompet", "type": "cash", "initial_balance": 100, "spendable": true})
	var account struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &account); err != nil || status != http.StatusCreated {
		t.Fatalf("status=%d body=%s", status, body)
	}
	path := "/v1/accounts/" + account.ID
	edit := map[string]any{"name": "Kas", "type": "cash", "initial_balance": 250, "spendable": true}
	for _, step := range []struct {
		name, method, path, token string
		body                      any
		status                    int
		field                     string
		want                      any
	}{
		{"edit", http.MethodPut, path, token, edit, http.StatusOK, "initial_balance", 250.0},
		{"edit without a balance does not empty it", http.MethodPut, path, token, map[string]any{"name": "Kas", "type": "cash", "spendable": true}, http.StatusBadRequest, "", nil},
		{"edit by another user", http.MethodPut, path, other, edit, http.StatusNotFound, "", nil},
		{"edit without a login", http.MethodPut, path, "", edit, http.StatusUnauthorized, "", nil},
		{"delete without the balance seen", http.MethodPost, path + "/archive", token, map[string]any{}, http.StatusBadRequest, "", nil},
		{"delete with an old balance", http.MethodPost, path + "/archive", token, map[string]any{"expected_balance": 100}, http.StatusConflict, "", nil},
		{"delete by another user", http.MethodPost, path + "/archive", other, map[string]any{"expected_balance": 250}, http.StatusNotFound, "", nil},
		{"delete", http.MethodPost, path + "/archive", token, map[string]any{"expected_balance": 250}, http.StatusOK, "name", "Kas"},
		{"edit after deleting", http.MethodPut, path, token, edit, http.StatusConflict, "", nil},
		{"restore by another user", http.MethodPost, path + "/restore", other, nil, http.StatusNotFound, "", nil},
		{"restore", http.MethodPost, path + "/restore", token, nil, http.StatusOK, "archived_at", nil},
		{"the old way without questions is gone", http.MethodDelete, path, token, nil, http.StatusMethodNotAllowed, "", nil},
	} {
		status, body := requestStatus(t, server.App(), step.method, step.path, step.token, step.body)
		if status != step.status {
			t.Fatalf("%s: status=%d body=%s", step.name, status, body)
		}
		if step.field == "" {
			continue
		}
		var got map[string]any
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatal(err)
		}
		if got[step.field] != step.want {
			t.Errorf("%s: %s is %v, want %v", step.name, step.field, got[step.field], step.want)
		}
	}
}
