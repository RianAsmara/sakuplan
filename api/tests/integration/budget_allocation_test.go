//go:build integration

package integration_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/adapters/system"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

func TestPostgresSetAllocation(t *testing.T) {
	store, cleanup := startPostgres(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC)
	ids := system.NewIDGenerator()
	budgets := postgres.NewBudgetRepo(store)
	svc := application.NewBudgetService(budgets, postgres.NewCategoryRepo(store), postgres.NewBillRepo(store), postgres.NewAuditRepo(store), store, fixedClock{now: now}, ids)
	user := createUser(t, postgres.NewUserRepo(store), ids, now)
	const food, transport = "00000000-0000-4000-8000-000000000101", "00000000-0000-4000-8000-000000000102"

	draft, err := svc.CreateDraft(ctx, user.ID, application.CreateBudgetInput{StartDate: now, EndDate: now.AddDate(0, 1, 0), ExpectedIncome: 1000, Allocations: map[string]domain.Money{food: 100}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Activate(ctx, user, draft.ID, false); err != nil {
		t.Fatal(err)
	}
	allocated := func() map[string]domain.Money {
		t.Helper()
		b, getErr := budgets.Get(ctx, user.ID, draft.ID)
		if getErr != nil {
			t.Fatal(getErr)
		}
		out := map[string]domain.Money{}
		for _, a := range b.Allocations {
			out[a.CategoryID] = a.Amount
		}
		return out
	}

	if _, err = svc.SetAllocation(ctx, user.ID, draft.ID, food, 300); err != nil {
		t.Fatal(err)
	}
	if got := allocated(); got[food] != 300 || len(got) != 1 {
		t.Fatalf("unexpected allocations: %v", got)
	}
	if _, err = svc.SetAllocation(ctx, ids.New(), draft.ID, food, 1); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected another user's budget to be hidden, got %v", err)
	}

	// Inside a caller's unit of work the change follows the caller's outcome.
	errCaller := errors.New("caller failed")
	err = store.WithinTransaction(ctx, func(txctx context.Context) error {
		if _, setErr := svc.SetAllocation(txctx, user.ID, draft.ID, food, 400); setErr != nil {
			return setErr
		}
		return errCaller
	})
	if !errors.Is(err, errCaller) {
		t.Fatalf("expected the caller's error, got %v", err)
	}
	if got := allocated(); got[food] != 300 {
		t.Fatalf("expected the nested change to roll back, got %v", got)
	}

	// Two concurrent edits that each fit only on their own must not both pass.
	if _, err = svc.SetAllocation(ctx, user.ID, draft.ID, food, 0); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make([]error, 2)
	for i, category := range []string{food, transport} {
		wg.Go(func() { _, results[i] = svc.SetAllocation(ctx, user.ID, draft.ID, category, 600) })
	}
	wg.Wait()
	if (results[0] == nil) == (results[1] == nil) {
		t.Fatalf("expected exactly one concurrent edit to succeed, got %v", results)
	}
	if got := allocated(); got[food]+got[transport] != 600 {
		t.Fatalf("budget was overallocated: %v", got)
	}
}
