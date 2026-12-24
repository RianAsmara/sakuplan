package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/testkit"
)

type inboxFixture struct {
	server        *Server
	notifications *testkit.Notifications
	suggestions   *testkit.Suggestions
	budgets       *testkit.Budgets
}

// newInboxServer wires only what the notification and suggestion routes need.
// User u1 has an active budget and one category spent without allocation.
func newInboxServer() inboxFixture {
	clock := testkit.Clock{Time: time.Date(2026, 7, 24, 4, 0, 0, 0, time.UTC)}
	ids := &testkit.IDs{}
	users, accounts, categories, budgets, goals := testkit.NewUsers(), testkit.NewAccounts(), testkit.NewCategories(), testkit.NewBudgets(), testkit.NewGoals()
	bills := &testkit.Bills{}
	txs := testkit.NewTransactions(accounts)
	notifications, suggestions := testkit.NewNotifications(), testkit.NewSuggestions(txs, budgets)

	users.ByID["u1"] = domain.User{ID: "u1", Status: domain.UserStatusActive, Timezone: "Asia/Jakarta"}
	categories.ByID["food"] = domain.Category{ID: "food", Name: "Makanan", Kind: domain.CategoryExpense, IsDefault: true}
	budgets.ByID["bp"] = domain.BudgetPeriod{ID: "bp", UserID: "u1", Status: domain.BudgetActive, ExpectedIncome: 1_000_000, StartDate: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 7, 31, 0, 0, 0, 0, time.UTC)}
	txs.ByID["t1"] = domain.Transaction{ID: "t1", UserID: "u1", Type: domain.TransactionExpense, CategoryID: "food", Amount: 55_000, OccurredAt: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)}

	planning := application.NewPlanningService(accounts, budgets, bills, goals, txs, clock)
	budgetService := application.NewBudgetService(budgets, categories, bills, &testkit.Audits{}, testkit.UOW{}, clock, ids)
	server := NewServer(Services{
		Budgets:       budgetService,
		Notifications: application.NewNotificationService(notifications, users, budgets, bills, goals, categories, txs, planning, clock, ids),
		Suggestions:   application.NewSuggestionService(suggestions, users, budgets, bills, categories, txs, budgetService, nil, application.DefaultExplanationLimits(), testkit.UOW{}, clock, ids),
	}, testAccess{}, ids, clock, nil, ProxyConfig{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	return inboxFixture{server: server, notifications: notifications, suggestions: suggestions, budgets: budgets}
}

func (f inboxFixture) call(t *testing.T, method, path, user string, body any, wantStatus int) map[string]any {
	t.Helper()
	token := ""
	if user != "" {
		token = "access:" + user
	}
	resp, raw := requestJSON(t, f.server.App(), method, path, token, body)
	_ = resp.Body.Close()
	if resp.StatusCode != wantStatus {
		t.Fatalf("%s %s = %d, want %d: %s", method, path, resp.StatusCode, wantStatus, raw)
	}
	out := map[string]any{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func TestNotificationInboxEndpoints(t *testing.T) {
	f := newInboxServer()
	empty := f.call(t, http.MethodGet, "/v1/notifications", "u1", nil, http.StatusOK)
	meta, _ := empty["meta"].(map[string]any)
	if data, ok := empty["data"].([]any); !ok || len(data) != 0 || meta["unread_count"] != float64(0) {
		t.Fatalf("unexpected empty inbox: %v", empty)
	}
	if _, ok := meta["next_cursor"]; ok {
		t.Fatal("next_cursor must be absent on the last page")
	}

	created := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	f.notifications.Items = []domain.Notification{
		{ID: "n1", UserID: "u1", Type: domain.NotificationBudget80, Message: "satu", CreatedAt: created},
		{ID: "n2", UserID: "u1", Type: domain.NotificationWeeklySummary, Message: "dua", CreatedAt: created.Add(time.Hour)},
	}
	page := f.call(t, http.MethodGet, "/v1/notifications?limit=1", "u1", nil, http.StatusOK)
	meta, _ = page["meta"].(map[string]any)
	data, _ := page["data"].([]any)
	item, _ := data[0].(map[string]any)
	if meta["next_cursor"] != "n2" || meta["unread_count"] != float64(2) || item["id"] != "n2" || item["type"] != "weekly_summary" {
		t.Fatalf("unexpected page: %v", page)
	}
	if readAt, ok := item["read_at"]; !ok || readAt != nil {
		t.Fatalf("read_at must be present and null, got %v", item)
	}

	first := f.call(t, http.MethodPost, "/v1/notifications/n1/read", "u1", nil, http.StatusOK)
	second := f.call(t, http.MethodPost, "/v1/notifications/n1/read", "u1", nil, http.StatusOK)
	if first["read_at"] == nil || first["read_at"] != second["read_at"] {
		t.Fatalf("read_at changed: %v then %v", first["read_at"], second["read_at"])
	}
	f.call(t, http.MethodPost, "/v1/notifications/n2/read", "u2", nil, http.StatusNotFound)
	f.call(t, http.MethodGet, "/v1/notifications?limit=abc", "u1", nil, http.StatusBadRequest)
	f.call(t, http.MethodGet, "/v1/notifications", "", nil, http.StatusUnauthorized)
}

func TestNotificationPreferencesEndpoints(t *testing.T) {
	f := newInboxServer()
	prefs := f.call(t, http.MethodGet, "/v1/notification-preferences", "u1", nil, http.StatusOK)
	if len(prefs) != 6 {
		t.Fatalf("expected six preferences, got %v", prefs)
	}
	for name, enabled := range prefs {
		if enabled != true {
			t.Fatalf("%s must default to true", name)
		}
	}
	prefs["goal_behind"] = false
	f.call(t, http.MethodPut, "/v1/notification-preferences", "u1", prefs, http.StatusOK)
	stored := f.call(t, http.MethodGet, "/v1/notification-preferences", "u1", nil, http.StatusOK)
	if stored["goal_behind"] != false || stored["budget_80"] != true {
		t.Fatalf("preferences not stored: %v", stored)
	}
	delete(prefs, "budget_80")
	f.call(t, http.MethodPut, "/v1/notification-preferences", "u1", prefs, http.StatusBadRequest)
}

func TestSuggestionEndpoints(t *testing.T) {
	f := newInboxServer()
	list := f.call(t, http.MethodGet, "/v1/planning/suggestions", "u1", nil, http.StatusOK)
	data, _ := list["data"].([]any)
	if len(data) != 1 {
		t.Fatalf("expected one suggestion, got %v", list)
	}
	item, _ := data[0].(map[string]any)
	if item["kind"] != "new" || item["category_name"] != "Makanan" || item["current_amount"] != float64(0) || item["suggested_amount"] != float64(60_000) || item["reason_code"] != "SPENDING_WITHOUT_ALLOCATION" || item["explanation_source"] != "template" || item["explanation"] == "" || len(item) != 9 {
		t.Fatalf("unexpected suggestion: %v", item)
	}
	id, _ := item["id"].(string)
	f.call(t, http.MethodPost, "/v1/planning/suggestions/"+id+"/apply", "u2", nil, http.StatusNotFound)
	budget := f.call(t, http.MethodPost, "/v1/planning/suggestions/"+id+"/apply", "u1", nil, http.StatusOK)
	if allocations, _ := budget["allocations"].([]any); budget["id"] != "bp" || len(allocations) != 1 {
		t.Fatalf("unexpected budget: %v", budget)
	}
	f.call(t, http.MethodPost, "/v1/planning/suggestions/"+id+"/apply", "u1", nil, http.StatusConflict)
	f.call(t, http.MethodPost, "/v1/planning/suggestions/"+id+"/dismiss", "u1", nil, http.StatusConflict)

	f = newInboxServer()
	list = f.call(t, http.MethodGet, "/v1/planning/suggestions", "u1", nil, http.StatusOK)
	data, _ = list["data"].([]any)
	item, _ = data[0].(map[string]any)
	id, _ = item["id"].(string)
	f.call(t, http.MethodPost, "/v1/planning/suggestions/"+id+"/dismiss", "u1", nil, http.StatusNoContent)
	list = f.call(t, http.MethodGet, "/v1/planning/suggestions", "u1", nil, http.StatusOK)
	if data, ok := list["data"].([]any); !ok || len(data) != 0 {
		t.Fatalf("dismissed suggestion still listed: %v", list)
	}
}
