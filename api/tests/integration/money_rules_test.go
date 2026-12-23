//go:build integration

package integration_test

import (
	"context"
	"errors"
	"maps"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/adapters/system"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

const (
	salaryCategory    = "00000000-0000-4000-8000-000000000001"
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
	clock     *stepClock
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
	budgeting *application.BudgetService
	planning  *application.PlanningService
	reporting *application.ReportingService
}

func newMoneyWorld(t *testing.T, store *postgres.Store, now time.Time) *moneyWorld {
	t.Helper()
	ctx := context.Background()
	clock, ids := &stepClock{now: now}, system.NewIDGenerator()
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
		t: t, ctx: ctx, jakarta: now.Location(), now: now, clock: clock, user: user, cash: cash, ids: ids,
		accounts: accounts, budgets: budgets, bills: bills, goals: goals,
		txs:       application.NewTransactionService(txRepo, accounts, categories, store, clock, ids),
		paying:    application.NewBillService(bills, accounts, categories, txRepo, store, clock, ids),
		saving:    application.NewGoalService(goals, accounts, txRepo, store, clock, ids),
		budgeting: application.NewBudgetService(budgets, categories, bills, postgres.NewAuditRepo(store), store, clock, ids),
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

func (w *moneyWorld) income(amount domain.Money) {
	w.t.Helper()
	if _, err := w.txs.Create(w.ctx, w.user.ID, application.CreateTransactionInput{AccountID: w.cash.ID, CategoryID: salaryCategory, Amount: amount, Type: domain.TransactionIncome, OccurredAt: w.now, IdempotencyKey: w.ids.New()}); err != nil {
		w.t.Fatal(err)
	}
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
	pool, cleanup := startPostgresPool(t)
	defer cleanup()
	store := postgres.NewStore(pool)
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
	t.Run("the worked example of the rulebook", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		w.user.MinimumBuffer = 250_000
		w.income(3_200_000)          // 1.000.000 opening + 3.200.000 = 4.200.000
		w.bill(300_000, 20, created) // 20 July and 20 August
		w.bill(150_000, 5, now)      // 5 August
		w.contribute(w.goal(500_000).ID, 200_000, now)
		got := w.wantUntilPayday(2_700_000) // 4.000.000 - 750.000 - 300.000 - 250.000
		want := domain.SafeToSpend{LiquidBalance: 4_000_000, UpcomingBills: 750_000, RemainingSavingsCommitment: 300_000, MinimumBuffer: 250_000, UntilPayday: 2_700_000, Daily: 128_571, DaysRemaining: 21, RiskLevel: "healthy"}
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
		dashboard, err := w.reporting.Dashboard(w.ctx, w.user, w.now)
		if err != nil {
			t.Fatal(err)
		}
		if dashboard.DaysUntilPayday != 20 || dashboard.SafeToSpendToday != 128_571 {
			t.Errorf("dashboard: %d days and %d today, want 20 and 128571", dashboard.DaysUntilPayday, dashboard.SafeToSpendToday)
		}
		if due := time.Date(2026, 7, 20, 0, 0, 0, 0, jakarta); dashboard.UpcomingBill == nil || !dashboard.UpcomingBill.DueDate.Equal(due) {
			t.Errorf("the overdue bill comes first: got %+v, want %v", dashboard.UpcomingBill, due)
		}
	})
	t.Run("a goal never reserves more than its target still needs", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		goal := w.goal(300_000) // target 10.000.000
		w.income(9_900_000)
		w.contribute(goal.ID, 9_900_000, created) // 100.000 short of the target, none of it this month
		w.wantUntilPayday(900_000)                // 1.000.000 - 100.000
	})
	t.Run("the budget's commitment counts contributions in its own period", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		w.activeBudget(500_000, 0)
		goal := w.goal(300_000)
		w.wantUntilPayday(500_000)                                                     // the larger of 300.000 and 500.000
		w.contribute(goal.ID, 100_000, time.Date(2026, 8, 1, 0, 0, 0, 0, jakarta))     // first instant of the period
		w.wantUntilPayday(500_000)                                                     // 900.000 - max(200.000, 400.000)
		w.contribute(goal.ID, 100_000, time.Date(2026, 7, 31, 23, 59, 59, 0, jakarta)) // the day before it
		w.wantUntilPayday(400_000)                                                     // 800.000 - max(200.000, 400.000)
	})
	t.Run("a transfer between liquid accounts changes nothing, one to savings costs its amount", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		w.goal(300_000)
		for _, tt := range []struct {
			spendable bool
			want      domain.Money
		}{{true, 700_000}, {false, 600_000}} {
			other, err := w.accounts.Create(w.ctx, domain.FinancialAccount{ID: w.ids.New(), UserID: w.user.ID, Name: w.ids.New(), Type: domain.AccountBank, Currency: "IDR", Spendable: tt.spendable, CreatedAt: now, UpdatedAt: now})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = w.txs.Create(w.ctx, w.user.ID, application.CreateTransactionInput{AccountID: w.cash.ID, DestinationID: other.ID, Amount: 100_000, Type: domain.TransactionTransfer, OccurredAt: now, IdempotencyKey: w.ids.New()}); err != nil {
				t.Fatal(err)
			}
			w.wantUntilPayday(tt.want)
		}
	})
	t.Run("replaying a payment after its reversal returns the original and moves no money", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		bill := w.bill(150_000, 10, now)
		in := application.MarkBillPaidInput{BillID: bill.ID, DueDate: time.Date(2026, 8, 10, 0, 0, 0, 0, jakarta), IdempotencyKey: "original-key", Timezone: w.user.Timezone}
		paid, err := w.paying.MarkPaid(w.ctx, w.user.ID, in)
		if err != nil {
			t.Fatal(err)
		}
		w.reverse(paid.TransactionID)
		again, err := w.paying.MarkPaid(w.ctx, w.user.ID, in)
		if err != nil || again.ID != paid.ID || again.VoidedAt == nil {
			t.Errorf("replay: got %+v, %v, want the voided occurrence %s", again, err, paid.ID)
		}
		if got := w.wantUntilPayday(850_000); got.LiquidBalance != 1_000_000 {
			t.Errorf("replay moved money: %d", got.LiquidBalance)
		}
	})
	t.Run("a retry without a time is the same request", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		in := application.CreateTransactionInput{AccountID: w.cash.ID, CategoryID: utilitiesCategory, Amount: 40_000, Type: domain.TransactionExpense, IdempotencyKey: "no-time-given"}
		first, err := w.txs.Create(w.ctx, w.user.ID, in)
		if err != nil {
			t.Fatal(err)
		}
		later := application.NewTransactionService(postgres.NewTransactionRepo(store), w.accounts, postgres.NewCategoryRepo(store), store, fixedClock{now: now.Add(time.Minute)}, w.ids)
		second, err := later.Create(w.ctx, w.user.ID, in)
		if err != nil || second.ID != first.ID {
			t.Errorf("retry a minute later: got %s, %v, want %s", second.ID, err, first.ID)
		}
		w.wantUntilPayday(960_000)
	})
	t.Run("activating over the income warns, and the override is audited (BUD-004)", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		w.bill(150_000, 20, created) // due once in the period
		draft, err := w.budgeting.CreateDraft(w.ctx, w.user.ID, application.CreateBudgetInput{
			StartDate: time.Date(2026, 8, 1, 0, 0, 0, 0, jakarta).UTC(), EndDate: time.Date(2026, 8, 31, 0, 0, 0, 0, jakarta).UTC(), Timezone: w.user.Timezone,
			ExpectedIncome: 1_000_000, SavingsCommitment: 300_000, MinimumBuffer: 200_000, Allocations: map[string]domain.Money{utilitiesCategory: 400_000},
		})
		if err != nil {
			t.Fatal(err)
		}
		// 150.000 + 300.000 + 200.000 + 400.000 = 1.050.000
		want := domain.BudgetShortfallError{ExpectedIncome: 1_000_000, FixedBills: 150_000, SavingsCommitment: 300_000, MinimumBuffer: 200_000, Allocations: 400_000, Shortfall: 50_000}
		var got domain.BudgetShortfallError
		if _, err = w.budgeting.Activate(w.ctx, w.user, draft.ID, false); !errors.As(err, &got) || got != want {
			t.Fatalf("got %v %+v, want %+v", err, got, want)
		}
		overrides := func() (count int) {
			t.Helper()
			if scanErr := pool.QueryRow(w.ctx, `SELECT count(*) FROM audit_logs WHERE target_id=$1 AND actor_id=$2 AND action='budget.shortfall_acknowledged'`, draft.ID, w.user.ID).Scan(&count); scanErr != nil {
				t.Fatal(scanErr)
			}
			return count
		}
		if overrides() != 0 {
			t.Error("a warning is not an override")
		}
		if _, err = w.budgeting.Activate(w.ctx, w.user, draft.ID, true); err != nil {
			t.Fatal(err)
		}
		active, err := w.budgeting.Active(w.ctx, w.user)
		if err != nil || active.StartDate.Format(time.DateOnly) != "2026-08-01" || active.EndDate.Format(time.DateOnly) != "2026-08-31" {
			t.Errorf("active budget: %+v, %v, want 1 to 31 August", active, err)
		}
		if overrides() != 1 {
			t.Error("the override was not audited")
		}
	})
	t.Run("a recommendation covers the seeded categories to the rupiah (REC-003)", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		w.bill(1_000_000, 20, created)
		categories := postgres.NewCategoryRepo(store)
		got, err := application.NewRecommendationService(categories, w.bills, w.clock).Recommend(w.ctx, w.user, domain.RecommendationInput{ExpectedIncome: 5_000_000, Mode: domain.RecommendationBalanced}, nil)
		if err != nil {
			t.Fatal(err)
		}
		seeded, err := categories.List(w.ctx, w.user.ID, domain.CategoryExpense, false)
		if err != nil {
			t.Fatal(err)
		}
		byName := map[string]domain.Money{}
		for _, category := range seeded {
			if amount, ok := got.Allocations[category.ID]; ok {
				byName[category.Name] = amount
			}
		}
		// 5.000.000 - 1.000.000 bills - 800.000 savings = 3.200.000 over 110 points.
		want := map[string]domain.Money{"Makanan dan Minuman": 1_163_636, "Transportasi": 581_818, "Tempat Tinggal": 581_818, "Kesehatan": 290_909, "Pendidikan": 290_909, "Hiburan": 290_910}
		if got.SavingsCommitment != 800_000 || got.Unallocated != 0 || !maps.Equal(byName, want) {
			t.Errorf("got %+v as %v, want %v", got, byName, want)
		}
	})
	t.Run("a report with only a start date runs to the end of the month", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		report, err := w.reporting.CashFlow(w.ctx, w.user, application.CashFlowInput{Start: time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)})
		if err != nil {
			t.Fatal(err)
		}
		if len(report.Trend) != 22 { // 10 to 31 August
			t.Errorf("got %d days, want 22", len(report.Trend))
		}
	})
}
