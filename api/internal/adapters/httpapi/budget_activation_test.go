package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/sakuplan/api/internal/domain"
)

func TestActivateBudgetShortfallHTTPFlow(t *testing.T) {
	server, fixtures := newTestServer() // 24 July 2026
	token := registerTestUser(t, server, "shortfall@example.com")
	fixtures.Categories.ByID["food"] = domain.Category{ID: "food", Kind: domain.CategoryExpense}

	status, body := requestStatus(t, server.App(), http.MethodPost, "/v1/budgets", token, map[string]any{
		"start_date": "2026-06-30T17:00:00Z", "end_date": "2026-07-30T17:00:00Z", "expected_income": 1000, "savings_commitment": 500, "minimum_buffer": 200, "allocations": map[string]any{"food": 350},
	})
	if status != http.StatusCreated {
		t.Fatalf("an overcommitted draft: status=%d body=%s", status, body)
	}
	var draft budgetResponse
	if err := json.Unmarshal(body, &draft); err != nil {
		t.Fatal(err)
	}
	if draft.StartDate.Day() != 1 || draft.EndDate.Day() != 31 {
		t.Fatalf("local midnight must keep its date: %v to %v", draft.StartDate, draft.EndDate)
	}

	path := "/v1/budgets/" + draft.ID + "/activate"
	status, body = requestStatus(t, server.App(), http.MethodPost, path, token, nil)
	var warning struct {
		Error struct {
			Code    string                   `json:"code"`
			Details map[string]*domain.Money `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &warning); err != nil {
		t.Fatal(err)
	}
	if status != http.StatusConflict || warning.Error.Code != "BUDGET_SHORTFALL" {
		t.Fatalf("status=%d body=%s", status, body)
	}
	for field, want := range map[string]domain.Money{"expected_income": 1000, "fixed_bills": 0, "savings_commitment": 500, "minimum_buffer": 200, "allocations": 350, "shortfall": 50} {
		if got := warning.Error.Details[field]; got == nil || *got != want {
			t.Errorf("details.%s: got %v, want %d", field, got, want)
		}
	}
	if status, body = requestStatus(t, server.App(), http.MethodPost, path, token, map[string]any{"acknowledge_shortfall": "yes"}); status != http.StatusBadRequest {
		t.Fatalf("invalid body: status=%d body=%s", status, body)
	}
	// 24 July 2026 with payday 25.
	status, body = requestStatus(t, server.App(), http.MethodGet, "/v1/budgets/next", token, nil)
	var next struct {
		Start string `json:"start_date"`
		End   string `json:"end_date"`
	}
	if err := json.Unmarshal(body, &next); err != nil || status != http.StatusOK || next.Start != "2026-06-25" || next.End != "2026-07-24" {
		t.Fatalf("next: status=%d body=%s", status, body)
	}
	if status, body = requestStatus(t, server.App(), http.MethodPost, path, token, map[string]any{"acknowledge_shortfall": true}); status != http.StatusOK {
		t.Fatalf("acknowledged: status=%d body=%s", status, body)
	}
	if status, body = requestStatus(t, server.App(), http.MethodGet, "/v1/budgets/active", token, nil); status != http.StatusOK {
		t.Fatalf("active: status=%d body=%s", status, body)
	}
	if status, body = requestStatus(t, server.App(), http.MethodGet, "/v1/budgets/next", token, nil); status != http.StatusConflict {
		t.Fatalf("next while one is active: status=%d body=%s", status, body)
	}
	if status, body = requestStatus(t, server.App(), http.MethodPost, path, "access:someone-else", nil); status != http.StatusNotFound {
		t.Fatalf("another user: status=%d body=%s", status, body)
	}
}
