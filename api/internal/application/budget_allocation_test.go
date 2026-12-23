package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/testkit"
)

func TestSetAllocation(t *testing.T) {
	now := time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name, user, category string
		status               domain.BudgetStatus
		amount               domain.Money
		wantErr              error
		wantFood, wantFun    domain.Money
	}{
		{"updates an active budget", "u1", "food", domain.BudgetActive, 700, nil, 700, 0},
		{"adds to a draft budget", "u1", "fun", domain.BudgetDraft, 300, nil, 500, 300},
		{"accepts exactly the expected income", "u1", "fun", domain.BudgetActive, 400, nil, 500, 400},
		{"accepts zero", "u1", "food", domain.BudgetActive, 0, nil, 0, 0},
		{"rejects exceeding the expected income", "u1", "fun", domain.BudgetActive, 401, domain.ErrBudgetOverallocated, 500, 0},
		{"rejects a closed budget", "u1", "food", domain.BudgetClosed, 100, domain.ErrConflict, 500, 0},
		{"rejects an income category", "u1", "salary", domain.BudgetActive, 100, domain.ErrInvalidInput, 500, 0},
		{"rejects an archived category", "u1", "old", domain.BudgetActive, 100, domain.ErrInvalidInput, 500, 0},
		{"rejects a negative amount", "u1", "food", domain.BudgetActive, -1, domain.ErrInvalidInput, 500, 0},
		{"hides another user's budget", "u2", "food", domain.BudgetActive, 100, domain.ErrNotFound, 500, 0},
		{"hides another user's category", "u1", "theirs", domain.BudgetActive, 100, domain.ErrNotFound, 500, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			budgets, categories, audits := testkit.NewBudgets(), testkit.NewCategories(), &testkit.Audits{}
			for _, c := range []domain.Category{
				{ID: "food", Kind: domain.CategoryExpense}, {ID: "fun", Kind: domain.CategoryExpense},
				{ID: "salary", Kind: domain.CategoryIncome}, {ID: "old", Kind: domain.CategoryExpense, ArchivedAt: &now},
				{ID: "theirs", UserID: "u2", Kind: domain.CategoryExpense},
			} {
				_, _ = categories.Create(ctx, c)
			}
			budgets.ByID["b1"] = domain.BudgetPeriod{ID: "b1", UserID: "u1", Status: tt.status, ExpectedIncome: 1000, MinimumBuffer: 100, Allocations: []domain.BudgetAllocation{{ID: "a1", BudgetPeriodID: "b1", CategoryID: "food", Amount: 500}}}
			svc := application.NewBudgetService(budgets, categories, audits, testkit.UOW{}, testkit.Clock{Time: now}, &testkit.IDs{})

			_, err := svc.SetAllocation(ctx, tt.user, "b1", tt.category, tt.amount)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got error %v, want %v", err, tt.wantErr)
			}
			if gotAudits := len(audits.Events); (gotAudits == 1) != (tt.wantErr == nil) {
				t.Fatalf("unexpected number of audit events: %d", gotAudits)
			}
			got := map[string]domain.Money{}
			for _, a := range budgets.ByID["b1"].Allocations {
				got[a.CategoryID] = a.Amount
			}
			if got["food"] != tt.wantFood || got["fun"] != tt.wantFun {
				t.Fatalf("unexpected allocations: %v", got)
			}
		})
	}
}
