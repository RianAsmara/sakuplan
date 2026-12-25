//go:build integration

package integration_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

type failingBudgets struct {
	domain.BudgetRepository
	left int
}

func (r *failingBudgets) Create(ctx context.Context, b domain.BudgetPeriod) (domain.BudgetPeriod, error) {
	if r.left--; r.left < 0 {
		return domain.BudgetPeriod{}, errors.New("the database is gone")
	}
	return r.BudgetRepository.Create(ctx, b)
}

// The family of the design document on 24 December, with 1,000,000 in the cash
// account they already have and 400,000 on a new one.
func TestPostgresMoneyOnboarding(t *testing.T) {
	pool, cleanup := startPostgresPool(t)
	defer cleanup()
	store := postgres.NewStore(pool)
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 24, 0, 30, 0, 0, jakarta) // still the 23rd in UTC
	money := func(v domain.Money) *domain.Money { return &v }
	service := func(w *moneyWorld, budgets domain.BudgetRepository) *application.OnboardingService {
		audits, categories := postgres.NewAuditRepo(store), postgres.NewCategoryRepo(store)
		accounts := application.NewAccountService(w.accounts, w.bills, postgres.NewTransactionRepo(store), audits, store, w.clock, w.ids)
		return application.NewOnboardingService(w.users, w.accounts, categories, budgets, w.bills, w.goals, audits, accounts, w.paying, w.saving, store, w.clock, w.ids)
	}
	answers := func(w *moneyWorld) application.OnboardingAnswers {
		const category = "00000000-0000-4000-8000-000000000"
		return application.OnboardingAnswers{
			Payday: 25, Income: money(8_000_000), Savings: 300_000,
			Accounts: []application.OnboardingAccount{{Ref: "new", Name: "GoPay", Type: domain.AccountEWallet, Balance: 400_000, Spendable: true}},
			Bills: []application.OnboardingBill{
				{Name: "Kontrakan", Amount: 2_000_000, DueDay: 1, CategoryID: category + "104", Account: w.cash.ID, FirstDueDate: "2027-01-01"},
				{Name: "Motor", Amount: 900_000, DueDay: 5, CategoryID: category + "110", Account: "new", FirstDueDate: "2027-01-05"},
				{Name: "Orang tua", Amount: 500_000, DueDay: 10, CategoryID: category + "109", Account: "new", FirstDueDate: "2027-01-10"},
			},
			Living: []application.OnboardingLiving{
				{Name: "Makan", CategoryID: category + "101", Amount: 1_800_000}, {Name: "Jajan", CategoryID: category + "101", Amount: 600_000},
				{Name: "Susu", CategoryID: category + "108", Amount: 1_000_000},
			},
			SavingGoal: &application.OnboardingGoal{Name: "Dana darurat"},
			LargeCosts: []application.OnboardingCost{{Name: "Sekolah", Amount: 3_000_000, Date: "2027-07-01"}},
		}
	}
	request := func(w *moneyWorld, svc *application.OnboardingService) application.ApplyOnboardingInput {
		w.t.Helper()
		in := application.ApplyOnboardingInput{Answers: answers(w), IdempotencyKey: "onboarding-1"}
		preview, err := svc.Preview(w.ctx, w.user.ID, in.Answers)
		if err != nil {
			w.t.Fatal(err)
		}
		in.PreviewID = preview.PreviewID
		return in
	}
	counts := func(w *moneyWorld) (out [4]int) {
		w.t.Helper()
		for i, table := range []string{"financial_accounts", "recurring_bills", "saving_goals", "budget_periods"} {
			if err := pool.QueryRow(w.ctx, `SELECT count(*) FROM `+table+` WHERE user_id=$1`, w.user.ID).Scan(&out[i]); err != nil {
				w.t.Fatal(err)
			}
		}
		return out
	}

	t.Run("home shows what the plan says", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		svc := service(w, w.budgets)
		if _, err := svc.Apply(w.ctx, w.user.ID, request(w, svc)); err != nil {
			t.Fatal(err)
		}
		// Reserve before payday: 5% of 1,400,000. No bill or goal asks yet.
		w.wantUntilPayday(1_400_000 - 70_000)

		// The next day the salary is in.
		//	bills to 25 January        2,000,000 + 900,000 + 500,000 = 3,400,000
		//	goals                      300,000 + 3,000,000/7 up = 728,572
		//	reserve                    8,000,000 * 5% = 400,000
		//	9,400,000 - 3,400,000 - 728,572 - 400,000 = 4,871,428
		// which is the living costs 3,400,000, the unallocated 71,428 and the
		// 1,400,000 from before.
		w.now = now.AddDate(0, 0, 1)
		w.clock.now = w.now
		w.income(8_000_000)
		got := w.wantUntilPayday(4_871_428)
		if got.UpcomingBills != 3_400_000 || got.RemainingSavingsCommitment != 728_572 || got.MinimumBuffer != 400_000 {
			t.Errorf("%+v", got)
		}
		budget, err := w.budgeting.Active(w.ctx, w.user)
		if err != nil || len(budget.Allocations) != 2 || budget.Allocations[0].Amount != 2_400_000 || budget.Allocations[1].Amount != 1_000_000 {
			t.Errorf("budget %+v, %v", budget, err)
		}
	})

	t.Run("the same request at the same time counts once", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		svc := service(w, w.budgets)
		in := request(w, svc)
		var group sync.WaitGroup
		errs := make([]error, 6)
		for i := range errs {
			group.Go(func() { _, errs[i] = svc.Apply(w.ctx, w.user.ID, in) })
		}
		group.Wait()
		if err := errors.Join(errs...); err != nil {
			t.Error(err)
		}
		if got := counts(w); got != [4]int{2, 3, 2, 2} {
			t.Errorf("accounts, bills, goals, budgets: %v", got)
		}
		in.IdempotencyKey = "onboarding-2"
		if _, err := svc.Apply(w.ctx, w.user.ID, in); !errors.Is(err, domain.ErrConflict) {
			t.Errorf("a second onboarding: %v", err)
		}
		in.IdempotencyKey, in.AcknowledgeShortfall = "onboarding-1", true
		if _, err := svc.Apply(w.ctx, w.user.ID, in); !errors.Is(err, domain.ErrIdempotencyConflict) {
			t.Errorf("another request with the same key: %v", err)
		}
	})

	t.Run("completed later, it is the same plan", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		svc := service(w, w.budgets)
		apply := func(a application.OnboardingAnswers, key string) (domain.User, error) {
			t.Helper()
			preview, err := svc.Preview(w.ctx, w.user.ID, a)
			if err != nil {
				t.Fatal(err)
			}
			return svc.Apply(w.ctx, w.user.ID, application.ApplyOnboardingInput{Answers: a, PreviewID: preview.PreviewID, IdempotencyKey: key})
		}
		first := answers(w)
		first.Living, first.SavingGoal.TargetAmount = nil, money(6_800_000)
		preview, err := svc.Preview(w.ctx, w.user.ID, first)
		if err != nil {
			t.Fatal(err)
		}
		request := application.ApplyOnboardingInput{Answers: first, PreviewID: preview.PreviewID, IdempotencyKey: "first-answers"}
		for range 2 { // a retry changes nothing
			if user, applyErr := svc.Apply(w.ctx, w.user.ID, request); applyErr != nil || user.Onboarding.Status != domain.OnboardingIncomplete {
				t.Fatalf("%+v, %v", user.Onboarding, applyErr)
			}
		}
		request.AcknowledgeShortfall = true
		if _, err = svc.Apply(w.ctx, w.user.ID, request); !errors.Is(err, domain.ErrIdempotencyConflict) {
			t.Errorf("another request with the same key: %v", err)
		}
		if got := counts(w); got != [4]int{2, 3, 2, 0} {
			t.Fatalf("accounts, bills, goals, budgets: %v", got)
		}
		ids := map[string]string{}
		goals, err := w.goals.List(w.ctx, w.user.ID, true)
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range goals {
			ids[g.Name] = g.ID
		}

		again := answers(w)
		again.Accounts, again.Bills = nil, []application.OnboardingBill{}
		if _, err = svc.Preview(w.ctx, w.user.ID, again); !errors.Is(err, domain.ErrConflict) {
			t.Errorf("a second goal of the same name: %v", err)
		}
		again.SavingGoal = &application.OnboardingGoal{GoalID: ids["Dana darurat"]}
		again.LargeCosts = []application.OnboardingCost{{GoalID: ids["Dana darurat"]}}
		if _, err = svc.Preview(w.ctx, w.user.ID, again); !errors.Is(err, domain.ErrConflict) {
			t.Errorf("one goal used twice: %v", err)
		}
		again.LargeCosts = []application.OnboardingCost{{GoalID: ids["Sekolah"]}}
		other := newMoneyWorld(t, store, now)
		if _, err = svc.Preview(w.ctx, other.user.ID, application.OnboardingAnswers{Payday: 25, SavingGoal: again.SavingGoal}); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("the goal of someone else: %v", err)
		}
		user, err := apply(again, "second-answers")
		if err != nil || user.Onboarding.Status != domain.OnboardingCompleted {
			t.Fatalf("%+v, %v", user.Onboarding, err)
		}
		if got := counts(w); got != [4]int{2, 3, 2, 2} {
			t.Errorf("accounts, bills, goals, budgets: %v", got)
		}
		// The figures of "home shows what the plan says".
		w.wantUntilPayday(1_400_000 - 70_000)
		w.now = now.AddDate(0, 0, 1)
		w.clock.now = w.now
		w.income(8_000_000)
		if got := w.wantUntilPayday(4_871_428); got.RemainingSavingsCommitment != 728_572 {
			t.Errorf("%+v", got)
		}
	})

	t.Run("a failure at the last step stores nothing", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		svc := service(w, &failingBudgets{BudgetRepository: w.budgets, left: 1})
		if _, err := svc.Apply(w.ctx, w.user.ID, request(w, svc)); err == nil {
			t.Fatal("it should have failed")
		}
		user, err := w.users.GetByID(w.ctx, w.user.ID)
		if got := counts(w); err != nil || got != [4]int{1, 0, 0, 0} || user.Onboarding.Status != domain.OnboardingPending {
			t.Errorf("left behind: %v, %+v, %v", got, user.Onboarding, err)
		}
	})

	t.Run("a payment after the preview asks for a new look", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		svc := service(w, w.budgets)
		in := request(w, svc)
		w.income(1)
		if _, err := svc.Apply(w.ctx, w.user.ID, in); !errors.Is(err, domain.ErrConflict) {
			t.Errorf("got %v", err)
		}
	})

	t.Run("what the user already has is counted once", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		w.bill(150_000, 20, time.Date(2026, 12, 1, 0, 0, 0, 0, jakarta)) // 20 December is overdue, 20 January is ahead
		w.goal(250_000)
		b := domain.BudgetPeriod{ID: w.ids.New(), UserID: w.user.ID, StartDate: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), Status: domain.BudgetActive, Source: domain.BudgetManual, CreatedAt: now, UpdatedAt: now}
		if _, err := w.budgets.Create(w.ctx, b); err != nil {
			t.Fatal(err)
		}
		svc := service(w, w.budgets)
		in := application.ApplyOnboardingInput{Answers: answers(w), IdempotencyKey: "onboarding-1", ReplaceBudgets: true}
		in.Answers.LargeCosts = nil
		preview, err := svc.Preview(w.ctx, w.user.ID, in.Answers)
		if err != nil {
			t.Fatal(err)
		}
		// 8,000,000 - 3,550,000 - 3,400,000 - 400,000 - 250,000 = 400,000
		if preview.First.Bills != 150_000 || preview.Full.Bills != 3_550_000 || preview.Full.ExistingGoals != 250_000 || preview.MostSavings != 400_000 || len(preview.Replaces) != 1 {
			t.Errorf("%+v\n%+v\n%+v", preview, preview.First, preview.Full)
		}
		in.PreviewID = preview.PreviewID
		if _, err = svc.Apply(w.ctx, w.user.ID, in); err != nil {
			t.Fatal(err)
		}
		if old, err := w.budgets.Get(w.ctx, w.user.ID, b.ID); err != nil || old.Status != domain.BudgetClosed {
			t.Errorf("the old budget is %s, %v", old.Status, err)
		}
		if got := counts(w); got != [4]int{2, 4, 2, 3} {
			t.Errorf("accounts, bills, goals, budgets: %v", got)
		}
		// Before payday the plan holds the same as home: 1,400,000 - 150,000 -
		// 113,334 living = 1,136,666; reserve 70,000; the goal's 250,000.
		if preview.First.ExistingGoals != 250_000 || preview.First.Unallocated != 816_666 {
			t.Errorf("%+v", preview.First)
		}
		// 1,400,000 - 150,000 overdue - the goal's 250,000 - 5% of 1,400,000
		w.wantUntilPayday(930_000)
	})

	// 1,400,000 in hand on 24 December. Beforehand home holds the buffer of
	// 500,000: 900,000, of which 113,334 is for living.
	t.Run("the buffer of the profile cannot be planned away", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		w.user.MinimumBuffer = 500_000
		if _, err := w.users.UpdateProfile(w.ctx, w.user); err != nil {
			t.Fatal(err)
		}
		svc := service(w, w.budgets)
		in := application.ApplyOnboardingInput{Answers: answers(w), IdempotencyKey: "onboarding-1"}
		in.Answers.Reserve, in.Answers.LargeCosts = money(100_000), nil
		preview, err := svc.Preview(w.ctx, w.user.ID, in.Answers)
		if err != nil {
			t.Fatal(err)
		}
		// 1,200,000 - 500,000 = 700,000 to save at most.
		if preview.First.Reserve != 500_000 || preview.First.Unallocated != 786_666 || preview.Full.Reserve != 500_000 || preview.MostSavings != 700_000 {
			t.Errorf("%+v\n%+v", preview.First, preview.Full)
		}
		in.PreviewID = preview.PreviewID
		if _, err = svc.Apply(w.ctx, w.user.ID, in); err != nil {
			t.Fatal(err)
		}
		w.wantUntilPayday(900_000)
	})

	// 1,400,000 in hand on 22 December; the salary comes on the 23rd.
	t.Run("a salary that comes early", func(t *testing.T) {
		w := newMoneyWorld(t, store, now.AddDate(0, 0, -2))
		svc := service(w, w.budgets)
		in := application.ApplyOnboardingInput{Answers: answers(w), IdempotencyKey: "onboarding-1"}
		in.Answers.NextIncomeOn, in.Answers.LargeCosts = "2026-12-23", nil
		preview, err := svc.Preview(w.ctx, w.user.ID, in.Answers)
		if err != nil {
			t.Fatal(err)
		}
		in.PreviewID = preview.PreviewID
		if _, err = svc.Apply(w.ctx, w.user.ID, in); err != nil {
			t.Fatal(err)
		}
		w.wantUntilPayday(1_330_000)

		w.now = w.now.AddDate(0, 0, 1)
		w.clock.now = w.now
		income, err := w.txs.Create(w.ctx, w.user.ID, application.CreateTransactionInput{AccountID: w.cash.ID, CategoryID: salaryCategory, Amount: 8_000_000, Type: domain.TransactionIncome, OccurredAt: w.now, IdempotencyKey: w.ids.New()})
		if err != nil {
			t.Fatal(err)
		}
		// 9,400,000 - 3,400,000 bills - 300,000 goal - 400,000 reserve, for the
		// days 23 December..25 January.
		if got := w.wantUntilPayday(5_300_000); got.DaysRemaining != 34 {
			t.Errorf("%d days", got.DaysRemaining)
		}
		w.reverse(income.ID)
		w.wantUntilPayday(1_330_000)
		w.income(8_000_000)
		// Saving for the new cycle counts for it, also after the payday.
		goals, err := w.goals.List(w.ctx, w.user.ID, true)
		if err != nil || len(goals) != 1 {
			t.Fatal(goals, err)
		}
		w.contribute(goals[0].ID, 300_000, w.now)
		if _, err = w.releasing.SetReleased(w.ctx, w.user.ID, true); err != nil {
			t.Fatal(err)
		}
		if w.user, err = w.users.GetByID(w.ctx, w.user.ID); err != nil {
			t.Fatal(err)
		}
		for range 4 { // 23..26 December, with the reserve released
			w.wantUntilPayday(5_700_000)
			w.now = w.now.AddDate(0, 0, 1)
			w.clock.now = w.now
		}
	})

	// 8,400,000 in hand on 24 December with the December salary in it. The plan
	// has 3,513,334 living, 386,666 unallocated and 400,000 of older money.
	t.Run("a salary that is in the balance already", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		svc := service(w, w.budgets)
		in := application.ApplyOnboardingInput{Answers: answers(w), IdempotencyKey: "onboarding-1"}
		in.Answers.IncomeReceived, in.Answers.LargeCosts, in.Answers.Accounts[0].Balance = true, nil, 7_400_000
		preview, err := svc.Preview(w.ctx, w.user.ID, in.Answers)
		if err != nil {
			t.Fatal(err)
		}
		if preview.Full.Living+preview.Full.Unallocated+preview.ExtraMoney != 4_300_000 {
			t.Errorf("%+v", preview.Full)
		}
		in.PreviewID = preview.PreviewID
		if w.user, err = svc.Apply(w.ctx, w.user.ID, in); err != nil {
			t.Fatal(err)
		}
		for range 3 {
			if got := w.wantUntilPayday(4_300_000); got.AwaitingIncome {
				t.Error("asks for a salary that is in")
			}
			w.now = w.now.AddDate(0, 0, 1)
		}
	})

	t.Run("migration", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		raw, err := os.ReadFile(filepath.Join("..", "..", "db", "migrations", "00009_onboarding.sql"))
		if err != nil {
			t.Fatal(err)
		}
		later, err := os.ReadFile(filepath.Join("..", "..", "db", "migrations", "00010_onboarding_incomplete.sql"))
		if err != nil {
			t.Fatal(err)
		}
		up, down, _ := strings.Cut(string(raw), "-- +goose Down")
		laterUp, laterDown, _ := strings.Cut(string(later), "-- +goose Down")
		if _, err = pool.Exec(w.ctx, `UPDATE users SET onboarding_status='incomplete' WHERE id=$1`, w.user.ID); err != nil {
			t.Fatal(err)
		}
		for _, sql := range []string{laterDown, down, up, laterUp} {
			if _, err = pool.Exec(w.ctx, sql); err != nil {
				t.Fatal(err)
			}
		}
		old, err := w.users.GetByID(w.ctx, w.user.ID)
		if err != nil || old.Onboarding.Status != domain.OnboardingSkipped {
			t.Errorf("someone from before: %+v, %v", old.Onboarding, err)
		}
		fresh := newMoneyWorld(t, store, now)
		if got, err := fresh.users.GetByID(w.ctx, fresh.user.ID); err != nil || got.Onboarding.Status != domain.OnboardingPending {
			t.Errorf("someone new: %+v, %v", got.Onboarding, err)
		}
	})
}
