//go:build integration

package integration_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

func TestPostgresSuggestionApplyEditsActiveBudget(t *testing.T) {
	store, cleanup := startPostgres(t)
	defer cleanup()
	ctx := context.Background()
	now := time.Date(2026, 10, 10, 3, 0, 0, 0, time.UTC)
	s := newInboxSetup(t, store, now)
	s.activeBudget(t, time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), map[string]domain.Money{foodCategory: 100_000})
	s.spend(t, foodCategory, 600_000, time.Date(2026, 7, 5, 0, 0, 0, 0, time.UTC))
	budgets := application.NewBudgetService(s.budgets, s.categories, s.bills, postgres.NewAuditRepo(store), store, s.clock, s.ids)
	svc := application.NewSuggestionService(s.suggestions, s.users, s.budgets, s.categories, s.transactions, budgets, nil, application.DefaultExplanationLimits(), store, s.clock, s.ids)
	items, err := svc.List(ctx, s.user.ID)
	if err != nil || len(items) != 1 {
		t.Fatalf("suggestions = %+v, %v", items, err)
	}
	budget, err := svc.Apply(ctx, s.user.ID, items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(budget.Allocations) != 1 || budget.Allocations[0].Amount != 200_000 {
		t.Fatalf("allocations = %+v", budget.Allocations)
	}
	if _, err = svc.Apply(ctx, s.user.ID, items[0].ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("second apply = %v", err)
	}
}
