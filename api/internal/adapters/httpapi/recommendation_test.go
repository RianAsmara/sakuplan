package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/sakuplan/api/internal/domain"
)

func TestRecommendationHTTPFlow(t *testing.T) {
	server, fixtures := newTestServer()
	token := registerTestUser(t, server, "recommend@example.com")
	fixtures.Categories.ByID["food"] = domain.Category{ID: "food", Kind: domain.CategoryExpense}
	const path = "/v1/planning/recommendations"

	status, body := requestStatus(t, server.App(), http.MethodPost, path, token, map[string]any{"expected_income": 1000, "debt_payments": 0, "minimum_buffer": 100, "mode": "balanced"})
	if status != http.StatusOK {
		t.Fatalf("status=%d body=%s", status, body)
	}
	var got recommendationResponse
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	// (1000 - 100) less 20% savings.
	if got.SavingsCommitment != 180 || got.Allocations["food"] != 720 || len(got.Allocations) != 1 {
		t.Fatalf("unexpected recommendation: %s", body)
	}
	status, body = requestStatus(t, server.App(), http.MethodPost, path, token, map[string]any{"expected_income": 1000, "fixed_bills": 2000, "debt_payments": 0, "minimum_buffer": 0, "mode": "balanced"})
	if status != http.StatusOK || strings.Contains(string(body), "null") || !strings.Contains(string(body), `"fixed_bills":2000`) || !strings.Contains(string(body), `"unallocated":-1000`) || !strings.Contains(string(body), "MANDATORY_OBLIGATIONS_EXCEED_INCOME") {
		t.Fatalf("status=%d body=%s", status, body)
	}
}
