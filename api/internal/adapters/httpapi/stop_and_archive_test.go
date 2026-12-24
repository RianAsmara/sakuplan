package httpapi

import (
	"encoding/json"
	"net/http"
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
	fixtures.Bills.Items = []domain.RecurringBill{{ID: "b1", UserID: owner, Name: "Kos", Amount: 100, DueDay: 30, Active: true, CreatedAt: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)}}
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
