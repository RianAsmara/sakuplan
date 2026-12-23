//go:build integration

package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/adapters/system"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

const (
	utilitiesCategory = "00000000-0000-4000-8000-000000000103"
	openingBalance    = domain.Money(1_000_000)
)

// moneyWorld is one user with one spendable cash account, on real services and
// a real database. Expected values in these tests are worked out by hand from
// the formulas in docs/PRD.md, never copied from the output.
type moneyWorld struct {
	t         *testing.T
	ctx       context.Context
	jakarta   *time.Location
	now       time.Time
	user      domain.User
	cash      domain.FinancialAccount
	ids       system.IDGenerator
	accounts  domain.AccountRepository
	budgets   domain.BudgetRepository
	bills     domain.BillRepository
	goals     domain.GoalRepository
	txs       *application.TransactionService
	paying    *application.BillService
	saving    *application.GoalService
	planning  *application.PlanningService
	reporting *application.ReportingService
}

func newMoneyWorld(t *testing.T, store *postgres.Store, now time.Time) *moneyWorld {
	t.Helper()
	ctx := context.Background()
	clock, ids := fixedClock{now: now}, system.NewIDGenerator()
	users, accounts, categories := postgres.NewUserRepo(store), postgres.NewAccountRepo(store), postgres.NewCategoryRepo(store)
	txRepo, budgets, bills, goals := postgres.NewTransactionRepo(store), postgres.NewBudgetRepo(store), postgres.NewBillRepo(store), postgres.NewGoalRepo(store)
	id := ids.New()
	user, err := users.Create(ctx, domain.User{ID: id, Email: id + "@example.com", DisplayName: "Money", PasswordHash: "x", Status: domain.UserStatusActive, Role: domain.RoleUser, Currency: "IDR", Timezone: "Asia/Jakarta", Payday: 25, AcceptedTermsVersion: "1", AcceptedPrivacyVersion: "1", CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	cash, err := accounts.Create(ctx, domain.FinancialAccount{ID: ids.New(), UserID: user.ID, Name: "Cash", Type: domain.AccountCash, Currency: "IDR", InitialBalance: openingBalance, Spendable: true, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	planning := application.NewPlanningService(accounts, budgets, bills, goals, clock)
	return &moneyWorld{
		t: t, ctx: ctx, jakarta: now.Location(), now: now, user: user, cash: cash, ids: ids,
		accounts: accounts, budgets: budgets, bills: bills, goals: goals,
		txs:       application.NewTransactionService(txRepo, accounts, categories, store, clock, ids),
		paying:    application.NewBillService(bills, accounts, categories, txRepo, store, clock, ids),
		saving:    application.NewGoalService(goals, accounts, txRepo, store, clock, ids),
		planning:  planning,
		reporting: application.NewReportingService(accounts, budgets, bills, goals, categories, txRepo, planning, clock),
	}
}

func (w *moneyWorld) bill(amount domain.Money, dueDay int, created time.Time) domain.RecurringBill {
	w.t.Helper()
	b, err := w.bills.Create(w.ctx, domain.RecurringBill{ID: w.ids.New(), UserID: w.user.ID, Name: "Listrik", Amount: amount, DueDay: dueDay, Frequency: domain.BillMonthly, CategoryID: utilitiesCategory, AccountID: w.cash.ID, Active: true, CreatedAt: created, UpdatedAt: created})
	if err != nil {
		w.t.Fatal(err)
	}
	return b
}

func (w *moneyWorld) goal(monthly domain.Money) domain.SavingGoal {
	w.t.Helper()
	g, err := w.goals.Create(w.ctx, domain.SavingGoal{ID: w.ids.New(), UserID: w.user.ID, Name: "Darurat", TargetAmount: 10_000_000, MonthlyCommitment: monthly, Status: domain.GoalActive, CreatedAt: w.now, UpdatedAt: w.now})
	if err != nil {
		w.t.Fatal(err)
	}
	return g
}

func (w *moneyWorld) contribute(goalID string, amount domain.Money, at time.Time) domain.GoalContribution {
	w.t.Helper()
	c, err := w.saving.Contribute(w.ctx, w.user.ID, application.ContributeInput{GoalID: goalID, AccountID: w.cash.ID, Amount: amount, OccurredAt: at, IdempotencyKey: w.ids.New()})
	if err != nil {
		w.t.Fatal(err)
	}
	return c
}

func (w *moneyWorld) reverse(transactionID string) {
	w.t.Helper()
	if _, err := w.txs.Reverse(w.ctx, w.user.ID, transactionID, application.ReverseTransactionInput{Reason: "salah catat", IdempotencyKey: w.ids.New()}); err != nil {
		w.t.Fatal(err)
	}
}

func (w *moneyWorld) activeBudget(savings domain.Money, allocation domain.Money) {
	w.t.Helper()
	b := domain.BudgetPeriod{ID: w.ids.New(), UserID: w.user.ID, StartDate: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC), ExpectedIncome: 5_000_000, SavingsCommitment: savings, Status: domain.BudgetActive, Source: domain.BudgetManual, CreatedAt: w.now, UpdatedAt: w.now}
	b.Allocations = []domain.BudgetAllocation{{ID: w.ids.New(), BudgetPeriodID: b.ID, CategoryID: utilitiesCategory, Amount: allocation}}
	if _, err := w.budgets.Create(w.ctx, b); err != nil {
		w.t.Fatal(err)
	}
}

func (w *moneyWorld) wantUntilPayday(want domain.Money) domain.SafeToSpend {
	w.t.Helper()
	got, err := w.planning.SafeToSpend(w.ctx, w.user, w.now)
	if err != nil {
		w.t.Fatal(err)
	}
	if got.UntilPayday != want {
		w.t.Errorf("safe until payday: got %d, want %d (%+v)", got.UntilPayday, want, got)
	}
	return got
}

func TestPostgresMoneyRules(t *testing.T) {
	store, cleanup := startPostgres(t)
	defer cleanup()
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 5, 9, 0, 0, 0, jakarta)
	created := time.Date(2026, 7, 1, 9, 0, 0, 0, jakarta)

	t.Run("a bill due today is reserved until paid (STS-002)", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		w.bill(150_000, 5, now)
		w.wantUntilPayday(850_000)
	})
	t.Run("an overdue bill stays reserved until paid (STS-002)", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		w.bill(150_000, 3, time.Date(2026, 8, 1, 9, 0, 0, 0, jakarta))
		w.wantUntilPayday(850_000)
	})
	t.Run("a bill left unpaid last month is reserved with this month's (BILL-003)", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		w.bill(150_000, 20, created) // 20 July and 20 August
		w.wantUntilPayday(700_000)
	})
	t.Run("a due date before the bill was added is not owed", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		w.bill(150_000, 3, now)
		w.wantUntilPayday(1_000_000)
	})
	t.Run("reversing a bill payment reserves the bill again and lets it be paid", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		bill := w.bill(150_000, 10, now)
		pay := func(key string) (domain.BillOccurrence, error) {
			return w.paying.MarkPaid(w.ctx, w.user.ID, application.MarkBillPaidInput{BillID: bill.ID, DueDate: time.Date(2026, 8, 10, 0, 0, 0, 0, jakarta), IdempotencyKey: key, Timezone: w.user.Timezone})
		}
		paid, err := pay("first-payment")
		if err != nil {
			t.Fatal(err)
		}
		w.wantUntilPayday(850_000)
		w.reverse(paid.TransactionID)
		if got := w.wantUntilPayday(850_000); got.LiquidBalance != 1_000_000 {
			t.Errorf("liquid balance after reversal: got %d, want 1000000", got.LiquidBalance)
		}
		if _, err = pay("second-payment"); err != nil {
			t.Errorf("paying again after a reversal: %v", err)
		}
		if got := w.wantUntilPayday(850_000); got.LiquidBalance != 850_000 {
			t.Errorf("liquid balance after paying again: got %d, want 850000", got.LiquidBalance)
		}
	})
	t.Run("reversing a contribution takes it out of the goal (BR-004)", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		goal := w.goal(300_000)
		w.wantUntilPayday(700_000)
		c := w.contribute(goal.ID, 300_000, now)
		w.wantUntilPayday(700_000)
		w.reverse(c.TransactionID)
		w.wantUntilPayday(700_000)
		total, err := w.goals.ContributedTotal(w.ctx, w.user.ID, goal.ID)
		if err != nil {
			t.Fatal(err)
		}
		if total != 0 {
			t.Errorf("goal progress after reversal: got %d, want 0", total)
		}
	})
	t.Run("saving toward a goal uses up the budget's savings commitment (STS-002)", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		w.activeBudget(300_000, 0)
		goal := w.goal(300_000)
		w.wantUntilPayday(700_000)
		w.contribute(goal.ID, 300_000, now)
		w.wantUntilPayday(700_000)
	})
	t.Run("the savings month follows the user's timezone (STS-007)", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		goal := w.goal(300_000)
		w.contribute(goal.ID, 300_000, time.Date(2026, 8, 1, 2, 0, 0, 0, jakarta)) // still July in UTC
		w.wantUntilPayday(700_000)
	})
	t.Run("budget spending follows the user's timezone (STS-007)", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		w.activeBudget(0, 500_000)
		if _, err := w.txs.Create(w.ctx, w.user.ID, application.CreateTransactionInput{AccountID: w.cash.ID, CategoryID: utilitiesCategory, Amount: 40_000, Type: domain.TransactionExpense, OccurredAt: time.Date(2026, 8, 1, 2, 0, 0, 0, jakarta), IdempotencyKey: w.ids.New()}); err != nil {
			t.Fatal(err)
		}
		dashboard, err := w.reporting.Dashboard(w.ctx, w.user, w.now)
		if err != nil {
			t.Fatal(err)
		}
		if dashboard.BudgetUsed != 40_000 {
			t.Errorf("budget used: got %d, want 40000", dashboard.BudgetUsed)
		}
		date := func(d int) time.Time { return time.Date(2026, 8, d, 0, 0, 0, 0, time.UTC) }
		report, err := w.reporting.CashFlow(w.ctx, w.user, application.CashFlowInput{Start: date(1), End: date(31)})
		if err != nil {
			t.Fatal(err)
		}
		if report.Expenses != 40_000 || len(report.Trend) != 31 || report.Trend[0].Expenses != 40_000 {
			t.Errorf("report with explicit dates: expenses %d, want 40000 on 1 August", report.Expenses)
		}
	})
	t.Run("a payday on the 31st does not skip February", func(t *testing.T) {
		w := newMoneyWorld(t, store, time.Date(2027, 1, 31, 9, 0, 0, 0, jakarta))
		w.user.Payday = 31
		got := w.wantUntilPayday(1_000_000)
		if got.DaysRemaining > 29 {
			t.Errorf("31 January to 28 February: got %d days", got.DaysRemaining)
		}
	})
}
