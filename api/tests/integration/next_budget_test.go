//go:build integration

package integration_test

import (
	"errors"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

func TestPostgresMoneyNextBudget(t *testing.T) {
	pool, cleanup := startPostgresPool(t)
	defer cleanup()
	store := postgres.NewStore(pool)
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	const food = "00000000-0000-4000-8000-000000000101"
	date := func(value string) time.Time {
		d, parseErr := time.Parse(time.DateOnly, value)
		if parseErr != nil {
			t.Fatal(parseErr)
		}
		return d
	}
	activate := func(w *moneyWorld, start, end string, income, savings, buffer domain.Money) {
		t.Helper()
		b, createErr := w.budgeting.CreateDraft(w.ctx, w.user.ID, application.CreateBudgetInput{StartDate: date(start), EndDate: date(end), ExpectedIncome: income, SavingsCommitment: savings, MinimumBuffer: buffer, Allocations: map[string]domain.Money{food: 2_400_000}})
		if createErr != nil {
			t.Fatal(createErr)
		}
		if _, createErr = w.budgeting.Activate(w.ctx, w.user, b.ID, true); createErr != nil {
			t.Fatal(createErr)
		}
	}
	propose := func(w *moneyWorld) (application.NextBudget, error) {
		return application.NewNextBudgetService(w.budgets, postgres.NewCategoryRepo(store), w.bills, w.goals, postgres.NewTransactionRepo(store), w.clock).Propose(w.ctx, w.user)
	}

	t.Run("a new cycle counts bills and goals again", func(t *testing.T) {
		// Just after midnight in Jakarta it is still the 24th in UTC.
		now := time.Date(2027, 1, 25, 0, 30, 0, 0, jakarta)
		w := newMoneyWorld(t, store, now)
		w.bill(150_000, 5, now)
		w.goal(300_000)
		school, createErr := w.goals.Create(w.ctx, domain.SavingGoal{ID: w.ids.New(), UserID: w.user.ID, Name: "Sekolah", TargetAmount: 3_000_000, TargetDate: date("2027-07-01"), MonthlyCommitment: 428_572, Status: domain.GoalActive, CommitmentStartsOn: date("2026-12-25"), CreatedAt: now, UpdatedAt: now})
		if createErr != nil {
			t.Fatal(createErr)
		}
		activate(w, "2026-12-25", "2027-01-24", 8_000_000, 728_572, 400_000)

		// Nothing was set aside for school: 3,000,000 over the six paydays from
		// 25 January through 25 June is 500,000. With 300,000 that is 800,000.
		want := func(when string) application.NextBudget {
			t.Helper()
			got, proposeErr := propose(w)
			if proposeErr != nil {
				t.Fatal(proposeErr)
			}
			if got.StartDate != "2027-01-25" || got.EndDate != "2027-02-24" || got.PreviousEnd != "2027-01-24" || got.ExpectedIncome != 8_000_000 || got.FixedBills != 150_000 ||
				got.SavingsCommitment != 800_000 || got.MinimumBuffer != 400_000 || got.Allocations[food] != 2_400_000 || len(got.Goals) != 2 {
				t.Errorf("%s: %+v", when, got)
			}
			return got
		}
		want("on payday")
		if _, contributeErr := w.saving.Contribute(w.ctx, w.user.ID, application.ContributeInput{GoalID: school.ID, AccountID: w.cash.ID, Amount: 100_000, OccurredAt: now, IdempotencyKey: "contribution-1"}); contributeErr != nil {
			t.Fatal(contributeErr)
		}
		got := want("after a contribution in this cycle")
		activate(w, got.StartDate, got.EndDate, got.ExpectedIncome, got.SavingsCommitment, got.MinimumBuffer)
		// 100,000 went out and is no longer asked for.
		w.wantUntilPayday(openingBalance - 150_000 - 800_000 - 400_000)
		if _, proposeErr := propose(w); !errors.Is(proposeErr, domain.ErrConflict) {
			t.Errorf("a budget covers today: %v", proposeErr)
		}
	})

	t.Run("no day is covered twice", func(t *testing.T) {
		w := newMoneyWorld(t, store, time.Date(2027, 1, 1, 9, 0, 0, 0, jakarta))
		got, proposeErr := propose(w)
		if proposeErr != nil || got.StartDate != "2026-12-25" || got.EndDate != "2027-01-24" || got.PreviousEnd != "" || got.ExpectedIncome != 0 {
			t.Errorf("without a budget: %+v, %v", got, proposeErr)
		}
		activate(w, "2026-12-01", "2026-12-31", 5_000_000, 250_000, 0)
		activate(w, "2027-01-20", "2027-01-31", 1_000_000, 0, 0)
		// Between the old and the later one. Without goals the savings are copied.
		if got, proposeErr = propose(w); proposeErr != nil || got.StartDate != "2027-01-01" || got.EndDate != "2027-01-19" || got.SavingsCommitment != 250_000 || got.ExpectedIncome != 5_000_000 {
			t.Errorf("between budgets: %+v, %v", got, proposeErr)
		}
	})
}
