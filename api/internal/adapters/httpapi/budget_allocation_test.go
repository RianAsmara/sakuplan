package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/sakuplan/api/internal/domain"
)

func TestSetBudgetAllocationHTTPFlow(t *testing.T) {
	server, fixtures := newTestServer()
	token := registerTestUser(t, server, "allocation@example.com")
	var owner string
	for id := range fixtures.Users.ByID {
		owner = id
	}
	fixtures.Categories.ByID["food"] = domain.Category{ID: "food", Kind: domain.CategoryExpense}
	fixtures.Budgets.ByID["b1"] = domain.BudgetPeriod{ID: "b1", UserID: owner, Status: domain.BudgetActive, ExpectedIncome: 1000}
	const path = "/v1/budgets/b1/allocations/food"

	resp, body := requestJSON(t, server.App(), http.MethodPut, path, token, map[string]any{"amount": 600})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	var got budgetResponse
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Allocations) != 1 || got.Allocations[0].Amount != 600 {
		t.Fatalf("unexpected budget: %+v", got)
	}
	for name, tt := range map[string]struct {
		path, token string
		body        map[string]any
		want        int
	}{
		"missing amount":  {path, token, map[string]any{}, http.StatusBadRequest},
		"over allocated":  {path, token, map[string]any{"amount": 1001}, http.StatusConflict},
		"unknown budget":  {"/v1/budgets/nope/allocations/food", token, map[string]any{"amount": 1}, http.StatusNotFound},
		"unauthenticated": {path, "", map[string]any{"amount": 1}, http.StatusUnauthorized},
	} {
		if resp, body := requestJSON(t, server.App(), http.MethodPut, tt.path, tt.token, tt.body); resp.StatusCode != tt.want {
			t.Errorf("%s: status=%d want=%d body=%s", name, resp.StatusCode, tt.want, body)
		}
	}
}
