package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/domain"
)

func TestStopBillAndArchiveGoalHTTPFlow(t *testing.T) {
	server, fixtures := newTestServer() // 24 July 2026
	token := registerTestUser(t, server, "stop@example.com")
	other := registerTestUser(t, server, "other@example.com")
	owner := ""
	for id, u := range fixtures.Users.ByID {
		if u.Email == "stop@example.com" {
			owner = id
		}
	}
	fixtures.Accounts.ByID["a1"] = domain.FinancialAccount{ID: "a1", UserID: owner}
	fixtures.Bills.Items = []domain.RecurringBill{{ID: "b1", UserID: owner, AccountID: "a1", Name: "Kos", Amount: 100, DueDay: 30, Active: true, CreatedAt: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)}}
	fixtures.Goals.Items["g1"] = domain.SavingGoal{ID: "g1", UserID: owner, Name: "Umrah", TargetAmount: 100, Status: domain.GoalActive}

	steps := []struct {
		name, path, token string
		body              any
		status            int
		field             string
		want              any
	}{
		{"stop", "/v1/bills/b1", token, map[string]any{"active": false}, http.StatusOK, "active", false},
		{"a stopped bill has no next due date", "/v1/bills/b1", token, map[string]any{"active": false}, http.StatusOK, "next_due_date", nil},
		{"start", "/v1/bills/b1", token, map[string]any{"active": true}, http.StatusOK, "next_due_date", "2026-07-30"},
		{"bill without a value", "/v1/bills/b1", token, map[string]any{}, http.StatusBadRequest, "", nil},
		{"bill of another user", "/v1/bills/b1", other, map[string]any{"active": false}, http.StatusNotFound, "", nil},
		{"bill without a login", "/v1/bills/b1", "", map[string]any{"active": false}, http.StatusUnauthorized, "", nil},
		{"archive", "/v1/goals/g1", token, map[string]any{"status": "archived"}, http.StatusOK, "status", "archived"},
		{"make active", "/v1/goals/g1", token, map[string]any{"status": "active"}, http.StatusOK, "status", "active"},
		{"unknown status", "/v1/goals/g1", token, map[string]any{"status": "completed"}, http.StatusBadRequest, "", nil},
		{"goal of another user", "/v1/goals/g1", other, map[string]any{"status": "archived"}, http.StatusNotFound, "", nil},
	}
	for _, step := range steps {
		status, body := requestStatus(t, server.App(), http.MethodPatch, step.path, step.token, step.body)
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

func TestReleaseBufferHTTPFlow(t *testing.T) {
	server, _ := newTestServer()
	token := registerTestUser(t, server, "buffer@example.com")
	profile := map[string]any{"display_name": "Buffer", "currency": "IDR", "timezone": "Asia/Jakarta", "payday": 25, "minimum_buffer": 50, "ai_consent": false}
	if status, body := requestStatus(t, server.App(), http.MethodPut, "/v1/me", token, profile); status != http.StatusOK {
		t.Fatalf("profile: %d %s", status, body)
	}
	for _, step := range []struct {
		method, token string
		status        int
		want          string
	}{
		{http.MethodPost, "", http.StatusUnauthorized, ""},
		{http.MethodPost, token, http.StatusOK, `"minimum_buffer":0,"until_payday":0`},
		{http.MethodPost, token, http.StatusOK, `"buffer_released":true`},
		{http.MethodDelete, token, http.StatusOK, `"minimum_buffer":50,"until_payday":-50`},
		{http.MethodDelete, token, http.StatusOK, `"buffer_released":false`},
	} {
		status, body := requestStatus(t, server.App(), step.method, "/v1/planning/buffer-release", step.token, nil)
		if status != step.status || !strings.Contains(string(body), step.want) {
			t.Errorf("%s: %d %s, want %d and %s", step.method, status, body, step.status, step.want)
		}
	}
}

func TestCreateBillWithFirstDueDate(t *testing.T) {
	server, fixtures := newTestServer() // 24 July 2026
	token := registerTestUser(t, server, "first-due@example.com")
	owner := ""
	for id := range fixtures.Users.ByID {
		owner = id
	}
	fixtures.Accounts.ByID["a"] = domain.FinancialAccount{ID: "a", UserID: owner}
	fixtures.Categories.ByID["c"] = domain.Category{ID: "c", UserID: owner, Kind: domain.CategoryExpense}
	for _, step := range []struct {
		first  any
		status int
		want   string
	}{
		{nil, http.StatusCreated, `"first_due_date":"2026-08-10"`},
		{"2026-06-10", http.StatusCreated, `"first_due_date":"2026-06-10"`},
		{"2026-06-10", http.StatusCreated, `"next_due_date":"2026-06-10"`},
		{"2026-06-11", http.StatusBadRequest, ""},
		{"10 Juni", http.StatusBadRequest, ""},
	} {
		body := map[string]any{"name": "Kos", "amount": 100, "due_day": 10, "frequency": "monthly", "category_id": "c", "account_id": "a"}
		if step.first != nil {
			body["first_due_date"] = step.first
		}
		status, response := requestStatus(t, server.App(), http.MethodPost, "/v1/bills", token, body)
		if status != step.status || !strings.Contains(string(response), step.want) {
			t.Errorf("%v: %d %s, want %d and %s", step.first, status, response, step.status, step.want)
		}
	}
}
