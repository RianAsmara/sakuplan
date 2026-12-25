package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/sakuplan/api/internal/domain"
)

func TestOnboardingHTTPFlow(t *testing.T) {
	server, f := newTestServer()
	const food = "00000000-0000-4000-8000-000000000101"
	f.Categories.ByID[food] = domain.Category{ID: food, Kind: domain.CategoryExpense, IsDefault: true}
	token := registerTestUser(t, server, "new@example.com")
	answers := map[string]any{
		"payday": 25, "income": 5_000_000, "savings": 100_000, "saving_goal": map[string]any{"name": "Motor", "target_amount": 5_000_000},
		"accounts": []any{map[string]any{"ref": "a", "name": "Dompet", "type": "cash", "balance": 1_000_000, "spendable": true}},
		"bills":    []any{}, "living": []any{map[string]any{"name": "Makan", "category_id": food, "amount": 2_000_000}},
	}
	call := func(name, method, path, as string, body any, headers map[string]string, want int) map[string]any {
		t.Helper()
		resp, raw := requestJSONWithHeaders(t, server.App(), method, path, as, body, headers)
		_ = resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("%s: status=%d body=%s", name, resp.StatusCode, raw)
		}
		var out map[string]any
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	status := func(want string) {
		t.Helper()
		if got := call("me", http.MethodGet, "/v1/me", token, nil, nil, http.StatusOK)["onboarding_status"]; got != want {
			t.Errorf("onboarding is %v, want %s", got, want)
		}
	}
	status("pending")
	call("no login", http.MethodPost, "/v1/onboarding/preview", "", answers, nil, http.StatusUnauthorized)
	call("money with a fraction", http.MethodPost, "/v1/onboarding/preview", token, map[string]any{"payday": 25, "income": 1.5}, nil, http.StatusBadRequest)
	call("skip", http.MethodPost, "/v1/onboarding/skip", token, nil, nil, http.StatusOK)
	status("skipped")
	preview := call("preview", http.MethodPost, "/v1/onboarding/preview", token, answers, nil, http.StatusOK)
	if preview["full"] == nil || len(f.Accounts.ByID) != 0 {
		t.Fatalf("preview %v, %d accounts stored", preview, len(f.Accounts.ByID))
	}
	apply := map[string]any{"answers": answers, "preview_id": preview["preview_id"]}
	key := map[string]string{"Idempotency-Key": "onboarding-1"}
	call("apply without a key", http.MethodPost, "/v1/onboarding/apply", token, apply, nil, http.StatusBadRequest)
	call("apply", http.MethodPost, "/v1/onboarding/apply", token, apply, key, http.StatusOK)
	call("retry", http.MethodPost, "/v1/onboarding/apply", token, apply, key, http.StatusOK)
	call("again", http.MethodPost, "/v1/onboarding/apply", token, apply, map[string]string{"Idempotency-Key": "onboarding-2"}, http.StatusConflict)
	status("completed")
	if len(f.Accounts.ByID) != 1 || len(f.Budgets.ByID) == 0 {
		t.Errorf("%d accounts, %d budgets", len(f.Accounts.ByID), len(f.Budgets.ByID))
	}
}
