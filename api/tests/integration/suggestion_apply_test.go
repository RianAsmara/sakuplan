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
	"github.com/sakuplan/api/internal/ports"
)

func TestPostgresSuggestionApplyEditsActiveBudget(t *testing.T) {
	store, cleanup := startPostgres(t)
	defer cleanup()
	ctx := context.Background()
	now := time.Date(2026, 10, 10, 3, 0, 0, 0, time.UTC)
	s := newInboxSetup(t, store, now)
	s.activeBudget(t, time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), map[string]domain.Money{foodCategory: 100_000})
	s.spend(t, foodCategory, 600_000, time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC))
	budgets := application.NewBudgetService(s.budgets, s.categories, s.bills, postgres.NewAuditRepo(store), store, s.clock, s.ids)
	svc := application.NewSuggestionService(s.suggestions, s.users, s.budgets, s.bills, s.categories, s.transactions, budgets, nil, application.DefaultExplanationLimits(), store, s.clock, s.ids)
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

type inventingExplainer struct{}

func (inventingExplainer) Explain(context.Context, ports.SuggestionFacts) (string, error) {
	return "Naikkan alokasi ke Rp9.000.000. Sisanya pasti untung 12% kalau diinvestasikan.", nil
}

func (s *inboxSetup) suggesting(e ports.SuggestionExplainer) *application.SuggestionService {
	budgeting := application.NewBudgetService(s.budgets, s.categories, s.bills, postgres.NewAuditRepo(s.store), s.store, s.clock, s.ids)
	return application.NewSuggestionService(s.suggestions, s.users, s.budgets, s.bills, s.categories, s.transactions, budgeting, e, application.DefaultExplanationLimits(), s.store, s.clock, s.ids)
}

func TestPostgresSuggestionsOnRealHistory(t *testing.T) {
	store, cleanup := startPostgres(t)
	defer cleanup()
	ctx := context.Background()
	jakarta := time.FixedZone("WIB", 7*3600)
	now := time.Date(2026, 8, 5, 9, 0, 0, 0, jakarta)
	july := time.Date(2026, 7, 1, 10, 0, 0, 0, jakarta)
	august := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	paying := func(s *inboxSetup) *application.BillService {
		return application.NewBillService(s.bills, s.accounts, s.categories, s.transactions, postgres.NewAuditRepo(store), store, fixedClock{now: july}, s.ids)
	}
	list := func(t *testing.T, s *inboxSetup, e ports.SuggestionExplainer) []application.ExplainedSuggestion {
		t.Helper()
		items, err := s.suggesting(e).List(ctx, s.user.ID)
		if err != nil {
			t.Fatal(err)
		}
		return items
	}

	// Rp150.000 of food in the last four days of July is about Rp1.160.000 a
	// month, so the allocation is right and nothing may be suggested.
	t.Run("four days are not a month", func(t *testing.T) {
		s := newInboxSetup(t, store, now)
		s.spend(t, foodCategory, 150_000, time.Date(2026, 7, 28, 12, 0, 0, 0, jakarta))
		s.activeBudget(t, august, map[string]domain.Money{foodCategory: 1_200_000, transportCategory: 300_000})
		if items := list(t, s, nil); len(items) != 0 {
			t.Errorf("got %+v, want none", items)
		}
	})
	// A bill payment on the 1st does not make the month complete either.
	t.Run("paying a bill is not the start of a history", func(t *testing.T) {
		s := newInboxSetup(t, store, now)
		payRent(t, paying(s), s, july)
		s.spend(t, foodCategory, 150_000, time.Date(2026, 7, 28, 12, 0, 0, 0, jakarta))
		s.activeBudget(t, august, map[string]domain.Money{foodCategory: 1_200_000})
		if items := list(t, s, nil); len(items) != 0 {
			t.Errorf("got %+v, want none", items)
		}
	})
	// Income 5.000.000, rent 2.500.000 as a bill, food 2.000.000: 500.000 free.
	t.Run("rent is not allocated on top of its bill", func(t *testing.T) {
		s := newInboxSetup(t, store, now)
		payRent(t, paying(s), s, july)
		s.spend(t, foodCategory, 2_400_000, july)
		s.spend(t, transportCategory, 300_000, july)
		s.activeBudget(t, august, map[string]domain.Money{foodCategory: 2_000_000})
		items := list(t, s, nil)
		if len(items) != 1 || items[0].CategoryID != foodCategory || items[0].SuggestedAmount != 2_400_000 {
			t.Fatalf("got %+v, want food 2.400.000 only: the rent is reserved and transport no longer fits", items)
		}
		// Another bill of 100.001 leaves 399.999, less than the increase of 400.000.
		water, err := paying(s).Create(ctx, s.user.ID, domain.RecurringBill{Name: "Air", Amount: 100_001, DueDay: 20, CategoryID: billCategory, AccountID: s.cash.ID})
		if err != nil {
			t.Fatal(err)
		}
		svc := s.suggesting(nil)
		if _, err = svc.Apply(ctx, s.user.ID, items[0].ID); !errors.Is(err, domain.ErrConflict) {
			t.Fatalf("applying past the income: got %v, want a conflict", err)
		}
		if _, err = paying(s).SetActive(ctx, s.user, water.ID, false); err != nil {
			t.Fatal(err)
		}
		if _, err = svc.Apply(ctx, s.user.ID, items[0].ID); err != nil {
			t.Fatalf("with that bill stopped it fits: %v", err)
		}
	})
	t.Run("invented figures never reach the user (AI-003)", func(t *testing.T) {
		s := newInboxSetup(t, store, now)
		user := s.user
		user.AIConsent, user.AIConsentVersion, user.AIConsentAt = true, domain.AIConsentVersion, &now
		if _, err := s.users.UpdateProfile(ctx, user); err != nil {
			t.Fatal(err)
		}
		s.spend(t, foodCategory, 1_500_000, july)
		s.activeBudget(t, august, map[string]domain.Money{foodCategory: 1_000_000})
		items := list(t, s, inventingExplainer{})
		if len(items) != 1 || items[0].Source != domain.ExplanationTemplate {
			t.Fatalf("got %+v, want the template", items)
		}
		// Stored before texts were checked.
		if err := s.suggestions.SaveExplanation(ctx, items[0].BudgetSuggestion, "Naikkan alokasi ke Rp9.000.000."); err != nil {
			t.Fatal(err)
		}
		if items = list(t, s, nil); items[0].AIExplanation == "" || items[0].Source != domain.ExplanationTemplate {
			t.Fatalf("got %+v, want the template although a text is stored", items[0])
		}
	})
}

func payRent(t *testing.T, paying *application.BillService, s *inboxSetup, due time.Time) {
	t.Helper()
	rent, err := paying.Create(context.Background(), s.user.ID, domain.RecurringBill{Name: "Kos", Amount: 2_500_000, DueDay: due.Day(), CategoryID: billCategory, AccountID: s.cash.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = paying.MarkPaid(context.Background(), s.user.ID, application.MarkBillPaidInput{BillID: rent.ID, DueDate: due, IdempotencyKey: "rent-payment", Timezone: "Asia/Jakarta"}); err != nil {
		t.Fatal(err)
	}
}
