package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/testkit"
)

type planningFixture struct {
	user     domain.User
	accounts *testkit.Accounts
	budgets  *testkit.Budgets
	goals    *testkit.Goals
	txs      *testkit.Transactions
}

func newPlanningFixture() *planningFixture {
	f := &planningFixture{user: domain.User{ID: "u1", Timezone: "Asia/Jakarta", Payday: 25}, accounts: testkit.NewAccounts(), budgets: testkit.NewBudgets(), goals: testkit.NewGoals()}
	f.txs = testkit.NewTransactions(f.accounts)
	f.goals.Transactions, f.goals.Accounts = f.txs, f.accounts
	_, _ = f.accounts.Create(context.Background(), domain.FinancialAccount{ID: "cash", UserID: "u1", InitialBalance: 2_000_000, Spendable: true})
	_, _ = f.accounts.Create(context.Background(), domain.FinancialAccount{ID: "savings", UserID: "u1", InitialBalance: 2_000_000})
	return f
}

func (f *planningFixture) goal(monthly, target domain.Money) {
	f.goals.Items["g"] = domain.SavingGoal{ID: "g", UserID: "u1", MonthlyCommitment: monthly, TargetAmount: target, Status: domain.GoalActive}
}

func (f *planningFixture) save(accountID string, amount domain.Money, at time.Time) {
	f.goals.Contributions = append(f.goals.Contributions, domain.GoalContribution{GoalID: "g", UserID: "u1", AccountID: accountID, Amount: amount, OccurredAt: at})
}

func (f *planningFixture) at(t *testing.T, at time.Time) domain.SafeToSpend {
	t.Helper()
	got, err := application.NewPlanningService(f.accounts, f.budgets, &testkit.Bills{}, f.goals, f.txs, testkit.Clock{Time: at}).SafeToSpend(context.Background(), f.user, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// openedAt sets the day the user's accounts were created.
func (f *planningFixture) openedAt(at time.Time) {
	for id, a := range f.accounts.ByID {
		a.CreatedAt = at
		f.accounts.ByID[id] = a
	}
}

func wib(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 9, 0, 0, 0, jakarta) }

func TestRemainingSavingsOfGoals(t *testing.T) {
	const target = 10_000_000
	today := wib(2026, 8, 5)
	cases := []struct {
		name   string
		target domain.Money
		setup  func(*planningFixture)
		want   domain.Money
	}{
		{"nothing saved", target, nil, 300_000},
		{"saved from a spendable account", target, func(f *planningFixture) { f.save("cash", 100_000, wib(2026, 8, 1)) }, 200_000},
		{"saved last month", target, func(f *planningFixture) { f.save("cash", 100_000, wib(2026, 7, 31)) }, 300_000},
		{"saved from an account that is not spendable", target, func(f *planningFixture) { f.save("savings", 100_000, wib(2026, 8, 1)) }, 300_000},
		{"which still counts for the target", 350_000, func(f *planningFixture) { f.save("savings", 100_000, wib(2026, 8, 1)) }, 250_000},
		{"both", 350_000, func(f *planningFixture) {
			f.save("savings", 100_000, wib(2026, 8, 1))
			f.save("cash", 100_000, wib(2026, 8, 1))
		}, 150_000},
		{"target reached", 300_000, func(f *planningFixture) { f.save("savings", 300_001, wib(2026, 8, 1)) }, 0},
		{"the account was archived afterwards", target, func(f *planningFixture) {
			f.save("cash", 100_000, wib(2026, 8, 1))
			_, _ = f.accounts.Create(context.Background(), domain.FinancialAccount{ID: "new", UserID: "u1", InitialBalance: 2_000_000, Spendable: true})
			_ = f.accounts.Archive(context.Background(), "u1", "cash", today)
		}, 200_000},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			f := newPlanningFixture()
			f.goal(300_000, tt.target)
			if tt.setup != nil {
				tt.setup(f)
			}
			if got := f.at(t, today); got.RemainingSavingsCommitment != tt.want || got.UntilPayday != 2_000_000-tt.want {
				t.Errorf("got %d reserved and %d until payday, want %d and %d", got.RemainingSavingsCommitment, got.UntilPayday, tt.want, 2_000_000-tt.want)
			}
		})
	}
}

// The budget wants 500.000 saved in August.
func TestBudgetCommitmentCountsSpendableAccountsOnly(t *testing.T) {
	f := newPlanningFixture()
	f.budgets.ByID["b"] = domain.BudgetPeriod{ID: "b", UserID: "u1", Status: domain.BudgetActive, StartDate: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC), SavingsCommitment: 500_000}
	f.save("cash", 100_000, wib(2026, 8, 2))
	f.save("savings", 200_000, wib(2026, 8, 2))
	if got := f.at(t, wib(2026, 8, 5)).RemainingSavingsCommitment; got != 400_000 {
		t.Errorf("got %d, want 400.000", got)
	}
}

func TestAwaitingIncome(t *testing.T) {
	income := func(at time.Time) domain.Transaction {
		return domain.Transaction{ID: "t", UserID: "u1", Type: domain.TransactionIncome, Amount: 1, OccurredAt: at}
	}
	reversed := income(wib(2026, 8, 26))
	reversed.ReversedByID = "r"
	expense := income(wib(2026, 8, 26))
	expense.Type = domain.TransactionExpense
	other := income(wib(2026, 8, 26))
	other.UserID = "u2"
	cases := []struct {
		name   string
		payday int
		today  time.Time
		tx     domain.Transaction
		want   bool
	}{
		{"payday, nothing recorded", 25, wib(2026, 8, 25), domain.Transaction{}, true},
		{"salary on payday", 25, wib(2026, 8, 25), income(wib(2026, 8, 25)), false},
		{"salary three days early", 25, wib(2026, 8, 26), income(time.Date(2026, 8, 22, 0, 0, 0, 0, jakarta)), false},
		{"income four days early", 25, wib(2026, 8, 26), income(time.Date(2026, 8, 21, 23, 59, 59, 0, jakarta)), true},
		{"last month's salary until the day before payday", 25, wib(2026, 9, 24), income(wib(2026, 8, 25)), false},
		{"last month's salary on payday", 25, wib(2026, 9, 25), income(wib(2026, 8, 25)), true},
		{"payday 31 fell on 28 February", 31, wib(2027, 3, 1), income(wib(2027, 2, 25)), false},
		{"but the 24th is too early for it", 31, wib(2027, 3, 1), income(wib(2027, 2, 24)), true},
		{"reversed", 25, wib(2026, 8, 27), reversed, true},
		{"an expense", 25, wib(2026, 8, 27), expense, true},
		{"another user's", 25, wib(2026, 8, 27), other, true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			f := newPlanningFixture()
			f.user.Payday = tt.payday
			before := f.at(t, tt.today).UntilPayday
			f.txs.ByID["t"] = tt.tx
			got := f.at(t, tt.today)
			if got.AwaitingIncome != tt.want {
				t.Errorf("awaiting income: got %t, want %t", got.AwaitingIncome, tt.want)
			}
			if got.UntilPayday != before {
				t.Errorf("the flag must not change the figure")
			}
		})
	}
}

// The opening balance may already hold a salary from before the first account.
func TestSalaryBeforeTheFirstAccountIsNotAskedFor(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*planningFixture)
		today time.Time
		want  bool
	}{
		{"accounts opened the day before payday", func(f *planningFixture) { f.openedAt(time.Date(2026, 8, 24, 23, 59, 0, 0, jakarta)) }, wib(2026, 8, 26), true},
		{"accounts opened on payday", func(f *planningFixture) { f.openedAt(time.Date(2026, 8, 24, 17, 0, 0, 0, time.UTC)) }, wib(2026, 8, 26), false}, // midnight in Jakarta
		{"accounts opened after payday", func(f *planningFixture) { f.openedAt(wib(2026, 8, 26)) }, wib(2026, 8, 26), false},
		{"asked for again at the next payday", func(f *planningFixture) { f.openedAt(wib(2026, 8, 26)) }, wib(2026, 9, 25), true},
		{"the first account was archived", func(f *planningFixture) {
			f.openedAt(wib(2026, 8, 26))
			first := f.accounts.ByID["savings"]
			first.CreatedAt, first.ArchivedAt = wib(2026, 8, 1), &first.UpdatedAt
			f.accounts.ByID["savings"] = first
		}, wib(2026, 8, 26), true},
		{"no account yet", func(f *planningFixture) { clear(f.accounts.ByID) }, wib(2026, 8, 26), false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			f := newPlanningFixture()
			tt.setup(f)
			if got := f.at(t, tt.today).AwaitingIncome; got != tt.want {
				t.Errorf("got %t, want %t", got, tt.want)
			}
		})
	}
}
