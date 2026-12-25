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
	users     domain.UserRepository
	accounts  domain.AccountRepository
	budgets   domain.BudgetRepository
	bills     domain.BillRepository
	goals     domain.GoalRepository
	txs       *application.TransactionService
	paying    *application.BillService
	saving    *application.GoalService
	budgeting *application.BudgetService
	planning  *application.PlanningService
	releasing *application.BufferService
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
	planning := application.NewPlanningService(accounts, budgets, bills, goals, txRepo, clock)
	return &moneyWorld{
		t: t, ctx: ctx, jakarta: now.Location(), now: now, clock: clock, user: user, cash: cash, ids: ids,
		users: users, accounts: accounts, budgets: budgets, bills: bills, goals: goals,
		txs:       application.NewTransactionService(txRepo, accounts, categories, store, clock, ids),
		paying:    application.NewBillService(bills, accounts, categories, txRepo, postgres.NewAuditRepo(store), store, clock, ids),
		saving:    application.NewGoalService(goals, accounts, txRepo, postgres.NewAuditRepo(store), store, clock, ids),
		budgeting: application.NewBudgetService(budgets, categories, bills, postgres.NewAuditRepo(store), store, clock, ids),
		planning:  planning,
		releasing: application.NewBufferService(users, postgres.NewAuditRepo(store), txRepo, budgets, store, clock, ids),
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
	g, err := w.goals.Create(w.ctx, domain.SavingGoal{ID: w.ids.New(), UserID: w.user.ID, Name: "Darurat", TargetAmount: 10_000_000, MonthlyCommitment: monthly, Status: domain.GoalActive, CommitmentStartsOn: w.now, CreatedAt: w.now, UpdatedAt: w.now})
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

	// 1,000,000 and a salary, with 150,000 due on 1 September. It is held once
	// the salary for 25 August is in, from 18 August on.
	for name, tt := range map[string]struct {
		paydays []int
		today   int
		want    domain.Money
	}{
		"a week early":                        {[]int{18}, 18, 1_850_000},
		"eight days early":                    {[]int{17}, 20, 2_000_000},
		"paid every week":                     {[]int{12, 19}, 19, 3_000_000},
		"early and still counted on the 26th": {[]int{22}, 26, 1_850_000},
	} {
		t.Run("a salary "+name+" (STS-002)", func(t *testing.T) {
			w := newMoneyWorld(t, store, now)
			w.bill(150_000, 1, time.Date(2026, 8, 5, 9, 0, 0, 0, jakarta))
			for _, day := range tt.paydays {
				w.now = time.Date(2026, 8, day, 0, 30, 0, 0, jakarta) // the day before in UTC
				w.clock.now = w.now
				w.income(1_000_000)
			}
			w.now = time.Date(2026, 8, tt.today, 9, 0, 0, 0, jakarta)
			w.wantUntilPayday(tt.want)
		})
	}
	t.Run("a buffer that was restored stays, also when the early salary is reversed", func(t *testing.T) {
		w := newMoneyWorld(t, store, time.Date(2026, 8, 19, 9, 0, 0, 0, jakarta))
		w.user.MinimumBuffer = 100_000
		if _, err := w.users.UpdateProfile(w.ctx, w.user); err != nil {
			t.Fatal(err)
		}
		release := func(released bool, want domain.Money) {
			t.Helper()
			var err error
			if w.user, err = w.releasing.SetReleased(w.ctx, w.user.ID, released); err != nil {
				t.Fatal(err)
			}
			w.wantUntilPayday(want)
		}
		release(true, 1_000_000)
		w.now = w.now.AddDate(0, 0, 1)
		w.clock.now = w.now
		salary, err := w.txs.Create(w.ctx, w.user.ID, application.CreateTransactionInput{AccountID: w.cash.ID, CategoryID: salaryCategory, Amount: 1_000_000, Type: domain.TransactionIncome, OccurredAt: w.now, IdempotencyKey: w.ids.New()})
		if err != nil {
			t.Fatal(err)
		}
		w.wantUntilPayday(1_900_000) // a new cycle holds the buffer again
		release(false, 1_900_000)
		w.reverse(salary.ID)
		if w.user, err = w.users.GetByID(w.ctx, w.user.ID); err != nil {
			t.Fatal(err)
		}
		w.wantUntilPayday(900_000)
	})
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
	t.Run("a stopped bill releases what it reserved and takes it back (BILL-001)", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		bill := w.bill(150_000, 20, created) // 20 July, never paid, and 20 August
		w.bill(40_000, 10, now)
		w.wantUntilPayday(660_000)
		set := func(active bool) {
			t.Helper()
			for range 2 { // repeating it changes nothing
				if got, setErr := w.paying.SetActive(w.ctx, w.user, bill.ID, active); setErr != nil || got.Active != active {
					t.Fatalf("set active %t: got %+v, %v", active, got, setErr)
				}
			}
		}
		at := func(m time.Month, d int) {
			w.now = time.Date(2026, m, d, 9, 0, 0, 0, jakarta)
			w.clock.now = w.now
		}
		set(false)
		w.wantUntilPayday(960_000)
		set(true)
		w.wantUntilPayday(660_000)

		// Stopped from 5 August to 21 October: August and September are skipped,
		// and so is 20 October. July stays owed, November is due before payday.
		set(false)
		at(10, 21)
		w.wantUntilPayday(1_000_000 - 3*40_000) // 10 August, September and October
		set(true)
		w.wantUntilPayday(1_000_000 - 3*40_000 - 150_000)
		at(10, 25)
		w.wantUntilPayday(1_000_000 - 4*40_000 - 2*150_000)

		if _, setErr := w.paying.SetActive(w.ctx, newMoneyWorld(t, store, now).user, bill.ID, false); !errors.Is(setErr, domain.ErrNotFound) {
			t.Errorf("another user: got %v, want not found", setErr)
		}
		var stopped, resumed int
		if scanErr := pool.QueryRow(w.ctx, `SELECT count(*) FILTER (WHERE action='bill.stopped'),count(*) FILTER (WHERE action='bill.resumed') FROM audit_logs WHERE target_id=$1 AND actor_id=$2`, bill.ID, w.user.ID).Scan(&stopped, &resumed); scanErr != nil || stopped != 2 || resumed != 2 {
			t.Errorf("audit: %d stops and %d starts, %v, want 2 and 2", stopped, resumed, scanErr)
		}
	})
	t.Run("parallel requests stop a bill once", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		bill := w.bill(150_000, 20, now)
		for _, active := range []bool{false, true} {
			_, errs := inParallel(func(int) (string, error) {
				_, setErr := w.paying.SetActive(w.ctx, w.user, bill.ID, active)
				return "", setErr
			})
			if joined := errors.Join(errs...); joined != nil {
				t.Fatal(joined)
			}
		}
		if got, getErr := w.bills.Get(w.ctx, w.user.ID, bill.ID); getErr != nil || len(got.Pauses) != 1 {
			t.Errorf("got %+v, %v, want one pause", got.Pauses, getErr)
		}
	})
	t.Run("an archived goal releases what it reserved and takes it back (GOAL-001)", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		goal := w.goal(300_000)
		w.contribute(goal.ID, 100_000, now)
		w.wantUntilPayday(700_000) // 900.000 - 200.000
		set := func(status domain.GoalStatus) error {
			_, setErr := w.saving.SetStatus(w.ctx, w.user.ID, goal.ID, status)
			return setErr
		}
		if setErr := set(domain.GoalArchived); setErr != nil {
			t.Fatal(setErr)
		}
		w.wantUntilPayday(900_000)
		if total, totalErr := w.goals.ContributedTotal(w.ctx, w.user.ID, goal.ID); totalErr != nil || total != 100_000 {
			t.Errorf("contributions of an archived goal: got %d, %v, want 100.000", total, totalErr)
		}
		namesake := w.goal(0) // the name is free while the goal is archived
		if setErr := set(domain.GoalActive); !errors.Is(setErr, domain.ErrConflict) {
			t.Errorf("name taken: got %v, want a conflict", setErr)
		}
		if _, setErr := w.saving.SetStatus(w.ctx, w.user.ID, namesake.ID, domain.GoalArchived); setErr != nil {
			t.Fatal(setErr)
		}
		if setErr := set(domain.GoalActive); setErr != nil {
			t.Fatal(setErr)
		}
		w.wantUntilPayday(700_000)
		if _, setErr := w.saving.SetStatus(w.ctx, newMoneyWorld(t, store, now).user.ID, goal.ID, domain.GoalArchived); !errors.Is(setErr, domain.ErrNotFound) {
			t.Errorf("another user: got %v, want not found", setErr)
		}
	})
	t.Run("saving from an account that is not spendable leaves the commitment (GOAL-003)", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		w.activeBudget(400_000, 0)
		goal := w.goal(300_000)
		savings, createErr := w.accounts.Create(w.ctx, domain.FinancialAccount{ID: w.ids.New(), UserID: w.user.ID, Name: "Tabungan", Type: domain.AccountBank, Currency: "IDR", InitialBalance: 500_000, CreatedAt: now, UpdatedAt: now})
		if createErr != nil {
			t.Fatal(createErr)
		}
		w.wantUntilPayday(600_000) // 1.000.000 - max(300.000, 400.000)
		c, saveErr := w.saving.Contribute(w.ctx, w.user.ID, application.ContributeInput{GoalID: goal.ID, AccountID: savings.ID, Amount: 100_000, OccurredAt: now, IdempotencyKey: w.ids.New()})
		if saveErr != nil {
			t.Fatal(saveErr)
		}
		w.wantUntilPayday(600_000)
		if total, totalErr := w.goals.ContributedTotal(w.ctx, w.user.ID, goal.ID); totalErr != nil || total != 100_000 {
			t.Errorf("toward the target: got %d, %v, want 100.000", total, totalErr)
		}
		w.reverse(c.TransactionID)
		w.wantUntilPayday(600_000)
		w.contribute(goal.ID, 100_000, now)
		w.wantUntilPayday(600_000) // 900.000 - max(200.000, 300.000)
	})
	t.Run("paying a bill does not use its category's allocation (BUD-005)", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		w.activeBudget(0, 200_000)
		bill := w.bill(150_000, 20, now)
		if _, payErr := w.paying.MarkPaid(w.ctx, w.user.ID, application.MarkBillPaidInput{BillID: bill.ID, DueDate: time.Date(2026, 8, 20, 0, 0, 0, 0, jakarta), IdempotencyKey: "pay-in-budget", Timezone: w.user.Timezone}); payErr != nil {
			t.Fatal(payErr)
		}
		dashboard, dashErr := w.reporting.Dashboard(w.ctx, w.user, now)
		report, reportErr := w.reporting.CashFlow(w.ctx, w.user, application.CashFlowInput{})
		if dashErr != nil || reportErr != nil {
			t.Fatal(dashErr, reportErr)
		}
		if dashboard.BudgetUsed != 0 || report.BudgetVsActual[0].Actual != 0 || report.Expenses != 150_000 {
			t.Errorf("got %d used, %d actual and %d expenses, want 0, 0 and 150.000", dashboard.BudgetUsed, report.BudgetVsActual[0].Actual, report.Expenses)
		}
	})
	t.Run("the salary is asked for from payday until it is recorded", func(t *testing.T) {
		w := newMoneyWorld(t, store, now) // first account on 5 August
		awaiting := func(at time.Time, want bool) {
			t.Helper()
			w.now, w.clock.now = at, at
			got, figureErr := w.planning.SafeToSpend(w.ctx, w.user, at)
			if figureErr != nil || got.AwaitingIncome != want {
				t.Errorf("on %s: got %t, %v, want %t", at.Format(time.DateOnly), got.AwaitingIncome, figureErr, want)
			}
		}
		awaiting(now, false) // the payday of 25 July came before the account
		awaiting(time.Date(2026, 8, 25, 0, 0, 0, 0, jakarta), true)
		w.income(1_000)
		awaiting(time.Date(2026, 8, 25, 0, 0, 1, 0, jakarta), false)
		awaiting(time.Date(2026, 9, 25, 0, 0, 0, 0, jakarta), true)
	})
	t.Run("commitments, budgets and the buffer last a payday cycle (STS-002)", func(t *testing.T) {
		w := newMoneyWorld(t, store, now) // 5 August, payday 25
		at := func(m time.Month, d int, want domain.Money) domain.SafeToSpend {
			t.Helper()
			w.now = time.Date(2026, m, d, 0, 0, 0, 0, jakarta)
			w.clock.now = w.now
			return w.wantUntilPayday(want)
		}
		goal := w.goal(300_000)
		b := domain.BudgetPeriod{ID: w.ids.New(), UserID: w.user.ID, StartDate: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC), ExpectedIncome: 1, SavingsCommitment: 500_000, MinimumBuffer: 50_000, Status: domain.BudgetActive, Source: domain.BudgetManual, CreatedAt: now, UpdatedAt: now}
		if _, budgetErr := w.budgets.Create(w.ctx, b); budgetErr != nil {
			t.Fatal(budgetErr)
		}
		w.wantUntilPayday(450_000) // 1.000.000 - max(300.000, 500.000) - 50.000
		at(8, 31, 450_000)
		at(9, 1, 450_000) // the budget is over, its commitment and buffer are not
		w.contribute(goal.ID, 100_000, w.now)
		w.wantUntilPayday(450_000)
		if user, setErr := w.releasing.SetReleased(w.ctx, w.user.ID, true); setErr != nil {
			t.Fatal(setErr)
		} else {
			w.user = user
		}
		if got := at(9, 24, 500_000); !got.BufferReleased || got.MinimumBuffer != 0 {
			t.Errorf("released: got %+v", got)
		}
		at(9, 25, 600_000) // 900.000 - 300.000 for the new cycle; the budget is gone
		b.ID, b.StartDate, b.EndDate = w.ids.New(), time.Date(2026, 9, 25, 0, 0, 0, 0, time.UTC), time.Date(2026, 10, 24, 0, 0, 0, 0, time.UTC)
		if _, budgetErr := w.budgets.Create(w.ctx, b); budgetErr != nil {
			t.Fatal(budgetErr)
		}
		if got := w.wantUntilPayday(350_000); got.BufferReleased { // 900.000 - 500.000 - 50.000
			t.Error("payday ends the release")
		}
	})
	t.Run("a budget that ends on payday counts for the cycle that begins then", func(t *testing.T) {
		w := newMoneyWorld(t, store, time.Date(2026, 8, 26, 9, 0, 0, 0, jakarta))
		b := domain.BudgetPeriod{ID: w.ids.New(), UserID: w.user.ID, StartDate: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 8, 25, 0, 0, 0, 0, time.UTC), ExpectedIncome: 1, SavingsCommitment: 100_000, Status: domain.BudgetActive, Source: domain.BudgetManual, CreatedAt: now, UpdatedAt: now}
		if _, budgetErr := w.budgets.Create(w.ctx, b); budgetErr != nil {
			t.Fatal(budgetErr)
		}
		w.wantUntilPayday(900_000)
	})
	t.Run("releasing or restoring the buffer twice is one event", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		for _, released := range []bool{true, true, false, false} {
			if _, setErr := w.releasing.SetReleased(w.ctx, w.user.ID, released); setErr != nil {
				t.Fatal(setErr)
			}
		}
		var events int
		if scanErr := pool.QueryRow(w.ctx, `SELECT count(*) FROM audit_logs WHERE actor_id=$1 AND action LIKE 'buffer.%'`, w.user.ID).Scan(&events); scanErr != nil || events != 2 {
			t.Errorf("audit: got %d events, %v, want 2", events, scanErr)
		}
	})
	t.Run("a bill can be overdue when it is added (BILL-001)", func(t *testing.T) {
		w := newMoneyWorld(t, store, now)
		overdue, addErr := w.paying.Create(w.ctx, w.user, domain.RecurringBill{Name: "Kos", Amount: 100_000, DueDay: 10, CategoryID: utilitiesCategory, AccountID: w.cash.ID, FirstDueDate: time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC)})
		if addErr != nil {
			t.Fatal(addErr)
		}
		w.wantUntilPayday(700_000) // 10 June, July and August
		if _, payErr := w.paying.MarkPaid(w.ctx, w.user.ID, application.MarkBillPaidInput{BillID: overdue.ID, DueDate: time.Date(2026, 6, 10, 0, 0, 0, 0, jakarta), IdempotencyKey: "pay-overdue", Timezone: w.user.Timezone}); payErr != nil {
			t.Fatal(payErr)
		}
		w.wantUntilPayday(700_000)
		if _, addErr = w.paying.Create(w.ctx, w.user, domain.RecurringBill{Name: "Internet", Amount: 50_000, DueDay: 20, CategoryID: utilitiesCategory, AccountID: w.cash.ID, FirstDueDate: time.Date(2026, 9, 20, 0, 0, 0, 0, time.UTC)}); addErr != nil {
			t.Fatal(addErr)
		}
		w.wantUntilPayday(700_000) // 20 August was paid before the app was used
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
