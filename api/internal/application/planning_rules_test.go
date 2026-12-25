package application_test

import (
	"context"
	"errors"
	"slices"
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

func (f *planningFixture) startsOn(day time.Time) {
	g := f.goals.Items["g"]
	g.CommitmentStartsOn = day
	f.goals.Items["g"] = g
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
	today := wib(2026, 8, 5) // the cycle of 25 July through 24 August
	cases := []struct {
		name   string
		today  time.Time
		target domain.Money
		setup  func(*planningFixture)
		want   domain.Money
	}{
		{"nothing saved", today, target, nil, 300_000},
		{"saved on the first day of the cycle", today, target, func(f *planningFixture) { f.save("cash", 100_000, time.Date(2026, 7, 25, 0, 0, 0, 0, jakarta)) }, 200_000},
		{"saved the day before it", today, target, func(f *planningFixture) { f.save("cash", 100_000, time.Date(2026, 7, 24, 23, 59, 59, 0, jakarta)) }, 300_000},
		{"a new month does not start again", wib(2026, 8, 1), target, func(f *planningFixture) { f.save("cash", 100_000, wib(2026, 7, 31)) }, 200_000},
		{"payday does", wib(2026, 8, 25), target, func(f *planningFixture) { f.save("cash", 100_000, wib(2026, 8, 24)) }, 300_000},
		{"what an earlier cycle left over is not added", wib(2026, 8, 25), target, nil, 300_000},
		{"more than the cycle asks", today, target, func(f *planningFixture) { f.save("cash", 400_000, today) }, 0},
		{"saved from an account that is not spendable", today, target, func(f *planningFixture) { f.save("savings", 100_000, today) }, 300_000},
		{"which still counts for the target", today, 350_000, func(f *planningFixture) { f.save("savings", 100_000, today) }, 250_000},
		{"both", today, 350_000, func(f *planningFixture) {
			f.save("savings", 100_000, today)
			f.save("cash", 100_000, today)
		}, 150_000},
		{"target reached", today, 300_000, func(f *planningFixture) { f.save("savings", 300_001, today) }, 0},
		{"the commitment starts tomorrow", today, target, func(f *planningFixture) { f.startsOn(wib(2026, 8, 6)) }, 0},
		{"the commitment starts today", today, target, func(f *planningFixture) { f.startsOn(time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)) }, 300_000},
		{"the account was archived afterwards", today, target, func(f *planningFixture) {
			f.save("cash", 100_000, today)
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
			if got := f.at(t, tt.today); got.RemainingSavingsCommitment != tt.want || got.UntilPayday != 2_000_000-tt.want {
				t.Errorf("got %d reserved and %d until payday, want %d and %d", got.RemainingSavingsCommitment, got.UntilPayday, tt.want, 2_000_000-tt.want)
			}
		})
	}
}

// August sets 500.000 aside to save and a buffer of 200.000. Payday is the 5th.
func TestBudgetThatEndedBeforePaydayStaysReserved(t *testing.T) {
	budget := func(id string, status domain.BudgetStatus, first, last time.Time, savings, buffer domain.Money) func(*planningFixture) {
		return func(f *planningFixture) {
			f.budgets.ByID[id] = domain.BudgetPeriod{ID: id, UserID: "u1", Status: status, StartDate: first, EndDate: last, SavingsCommitment: savings, MinimumBuffer: buffer}
		}
	}
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 0, 0, 0, 0, time.UTC) }
	august := budget("aug", domain.BudgetActive, day(8, 1), day(8, 31), 500_000, 200_000)
	cases := []struct {
		name            string
		today           time.Time
		setup           []func(*planningFixture)
		savings, buffer domain.Money
	}{
		{"last day", wib(2026, 8, 31), []func(*planningFixture){august}, 500_000, 200_000},
		{"the day after", wib(2026, 9, 1), []func(*planningFixture){august}, 500_000, 200_000},
		{"the day before payday", wib(2026, 9, 4), []func(*planningFixture){august}, 500_000, 200_000},
		{"payday", wib(2026, 9, 5), []func(*planningFixture){august}, 0, 0},
		{"part was saved", wib(2026, 9, 1), []func(*planningFixture){august, func(f *planningFixture) { f.save("cash", 200_000, wib(2026, 8, 20)) }}, 300_000, 200_000},
		{"saved from an account that is not spendable", wib(2026, 9, 1), []func(*planningFixture){august, func(f *planningFixture) { f.save("savings", 200_000, wib(2026, 8, 20)) }}, 500_000, 200_000},
		{"the larger of two, the old one", wib(2026, 9, 1), []func(*planningFixture){august, budget("sep", domain.BudgetActive, day(9, 1), day(9, 30), 50_000, 10_000)}, 500_000, 200_000},
		{"the larger of two, one from each", wib(2026, 9, 1), []func(*planningFixture){august, budget("sep", domain.BudgetActive, day(9, 1), day(9, 30), 600_000, 10_000)}, 600_000, 200_000},
		{"after payday only the new one", wib(2026, 9, 5), []func(*planningFixture){august, budget("sep", domain.BudgetActive, day(9, 1), day(9, 30), 50_000, 10_000)}, 50_000, 10_000},
		{"saved after it ended", wib(2026, 9, 2), []func(*planningFixture){august, func(f *planningFixture) { f.save("cash", 200_000, wib(2026, 9, 2)) }}, 300_000, 200_000},
		{"saved after it ended counts for both", wib(2026, 9, 2), []func(*planningFixture){august, budget("sep", domain.BudgetActive, day(9, 1), day(9, 30), 600_000, 10_000), func(f *planningFixture) { f.save("cash", 200_000, wib(2026, 9, 2)) }}, 400_000, 200_000},
		{"saved before it began", wib(2026, 9, 1), []func(*planningFixture){august, func(f *planningFixture) { f.save("cash", 200_000, wib(2026, 7, 31)) }}, 500_000, 200_000},
		{"another budget begins later", wib(2026, 9, 1), []func(*planningFixture){august, budget("sep", domain.BudgetActive, day(9, 2), day(9, 30), 50_000, 10_000)}, 500_000, 200_000},
		{"a draft does not replace it", wib(2026, 9, 1), []func(*planningFixture){august, budget("sep", domain.BudgetDraft, day(9, 1), day(9, 30), 50_000, 10_000)}, 500_000, 200_000},
		{"ended on payday", wib(2026, 9, 6), []func(*planningFixture){budget("b", domain.BudgetActive, day(8, 6), day(9, 5), 500_000, 200_000)}, 500_000, 200_000},
		{"ended the day before the last payday", wib(2026, 9, 6), []func(*planningFixture){budget("b", domain.BudgetActive, day(8, 6), day(9, 4), 500_000, 200_000)}, 0, 0},
		{"the larger of two that ended", wib(2026, 9, 4), []func(*planningFixture){budget("a", domain.BudgetActive, day(8, 6), day(8, 20), 900_000, 900_000), budget("b", domain.BudgetActive, day(8, 21), day(9, 1), 500_000, 200_000)}, 900_000, 900_000},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			f := newPlanningFixture()
			f.user.Payday = 5
			for _, setup := range tt.setup {
				setup(f)
			}
			if got := f.at(t, tt.today); got.RemainingSavingsCommitment != tt.savings || got.MinimumBuffer != tt.buffer {
				t.Errorf("got savings %d and buffer %d, want %d and %d", got.RemainingSavingsCommitment, got.MinimumBuffer, tt.savings, tt.buffer)
			}
		})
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

func TestReleasingTheBuffer(t *testing.T) {
	ctx := context.Background()
	f := newPlanningFixture()
	users, audits, clock := testkit.NewUsers(), &testkit.Audits{}, &testkit.Clock{Time: wib(2026, 8, 5)}
	f.user.MinimumBuffer = 250_000
	users.ByID["u1"] = f.user
	f.budgets.ByID["b"] = domain.BudgetPeriod{ID: "b", UserID: "u1", Status: domain.BudgetActive, StartDate: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC), MinimumBuffer: 400_000}
	svc := application.NewBufferService(users, audits, testkit.NewTransactions(nil), testkit.NewBudgets(), testkit.UOW{}, clock, &testkit.IDs{})
	want := func(at time.Time, until domain.Money, released bool) {
		t.Helper()
		clock.Time = at
		f.user = users.ByID["u1"]
		if got := f.at(t, at); got.UntilPayday != until || got.BufferReleased != released || got.MinimumBuffer != 2_000_000-until {
			t.Errorf("on %s: %+v, want %d until payday, released %t", at.Format(time.DateOnly), got, until, released)
		}
	}
	set := func(released bool) {
		t.Helper()
		for range 2 { // the second changes nothing
			if _, err := svc.SetReleased(ctx, "u1", released); err != nil {
				t.Fatal(err)
			}
		}
	}
	want(wib(2026, 8, 5), 1_600_000, false)
	set(false)
	set(true)
	want(wib(2026, 8, 5), 2_000_000, true)
	set(false)
	want(wib(2026, 8, 5), 1_600_000, false)
	set(true)
	want(time.Date(2026, 8, 24, 23, 59, 59, 0, jakarta), 2_000_000, true)
	want(time.Date(2026, 8, 25, 0, 0, 0, 0, jakarta), 1_600_000, false) // payday ends it
	set(false)                                                          // nothing to restore anymore
	set(true)                                                           // released on payday itself: the whole new cycle
	want(time.Date(2026, 9, 24, 23, 59, 59, 0, jakarta), 2_000_000, true)
	want(time.Date(2026, 9, 25, 0, 0, 0, 0, jakarta), 1_600_000, false)

	got := actions(audits)
	if wantLog := []string{"u1 buffer.released user u1", "u1 buffer.restored user u1", "u1 buffer.released user u1", "u1 buffer.released user u1"}; !slices.Equal(got, wantLog) {
		t.Errorf("audit: got %v, want %v", got, wantLog)
	}
	if _, err := svc.SetReleased(ctx, "nobody", true); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown user: got %v, want not found", err)
	}
}
