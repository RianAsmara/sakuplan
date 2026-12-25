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

var (
	jakarta = time.FixedZone("WIB", 7*3600)
	// billCreated keeps July 2026 the first due month in these tests.
	billCreated = time.Date(2026, 6, 26, 0, 0, 0, 0, time.UTC)
)

type notificationFixture struct {
	svc        *application.NotificationService
	repo       *testkit.Notifications
	users      *testkit.Users
	accounts   *testkit.Accounts
	txs        *testkit.Transactions
	budgets    *testkit.Budgets
	bills      *testkit.Bills
	goals      *testkit.Goals
	categories *testkit.Categories
}

func newNotificationFixture(t *testing.T) *notificationFixture {
	t.Helper()
	f := &notificationFixture{repo: testkit.NewNotifications(), users: testkit.NewUsers(), accounts: testkit.NewAccounts(), budgets: testkit.NewBudgets(), bills: &testkit.Bills{}, goals: testkit.NewGoals(), categories: testkit.NewCategories()}
	f.txs = testkit.NewTransactions(f.accounts)
	f.repo.Users, f.repo.Transactions, f.repo.Accounts, f.repo.Bills = f.users, f.txs, f.accounts, f.bills
	clock := testkit.Clock{Time: time.Date(2026, 7, 22, 3, 0, 0, 0, time.UTC)}
	planning := application.NewPlanningService(f.accounts, f.budgets, f.bills, f.goals, f.txs, clock)
	f.svc = application.NewNotificationService(f.repo, f.users, f.budgets, f.bills, f.goals, f.categories, f.txs, planning, clock, &testkit.IDs{})
	f.addUser("u1")
	expenseCategory(f.categories, "food", "Makanan")
	return f
}

func (f *notificationFixture) addUser(id string) {
	f.users.ByID[id] = domain.User{ID: id, Status: domain.UserStatusActive, Timezone: "Asia/Jakarta", Payday: 25, CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
}

// spend records an expense that debits the account like the real ledger does.
func (f *notificationFixture) spend(id, accountID string, amount domain.Money, at time.Time) {
	_, _ = f.txs.Create(context.Background(), domain.Transaction{ID: id, UserID: "u1", Type: domain.TransactionExpense, CategoryID: "food", Amount: amount, OccurredAt: at, IdempotencyKey: id,
		Entries: []domain.TransactionEntry{{AccountID: accountID, Direction: domain.EntryDebit, Amount: amount}}})
}

func (f *notificationFixture) scan(t *testing.T, at time.Time) {
	t.Helper()
	if err := f.svc.ScanUser(context.Background(), "u1", at); err != nil {
		t.Fatal(err)
	}
}

func (f *notificationFixture) messages(kind domain.NotificationType) []string {
	out := []string{}
	for _, n := range f.repo.Items {
		if n.Type == kind {
			out = append(out, n.Message)
		}
	}
	return out
}

func wantMessages(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("messages = %q, want %q", got, want)
	}
}

func TestScanBillReminder(t *testing.T) {
	const message = "Tagihan Listrik sebesar Rp1.250.000 jatuh tempo pada 25 Juli 2026."
	paidJuly := time.Date(2026, 7, 25, 0, 0, 0, 0, time.UTC)
	paidAugust := time.Date(2026, 8, 25, 0, 0, 0, 0, time.UTC)
	paidJune := time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		at   time.Time
		paid *time.Time
		want []string
	}{
		{"first day of the reminder window", time.Date(2026, 7, 22, 9, 0, 0, 0, jakarta), nil, []string{message}},
		{"day before the window", time.Date(2026, 7, 21, 9, 0, 0, 0, jakarta), nil, nil},
		{"window opens at local midnight, still the day before in UTC", time.Date(2026, 7, 21, 17, 30, 0, 0, time.UTC), nil, []string{message}},
		{"on the due date", time.Date(2026, 7, 25, 23, 0, 0, 0, jakarta), nil, []string{message}},
		{"after the due date", time.Date(2026, 7, 26, 9, 0, 0, 0, jakarta), nil, nil},
		{"period already paid", time.Date(2026, 7, 23, 9, 0, 0, 0, jakarta), &paidJuly, nil},
		{"a later period paid first", time.Date(2026, 7, 23, 9, 0, 0, 0, jakarta), &paidAugust, []string{message}},
		{"only the previous period paid", time.Date(2026, 7, 23, 9, 0, 0, 0, jakarta), &paidJune, []string{message}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newNotificationFixture(t)
			f.bills.Items = []domain.RecurringBill{{ID: "b1", UserID: "u1", Name: "Listrik", Amount: 1_250_000, DueDay: 25, Frequency: domain.BillMonthly, ReminderDays: 3, Active: true, CreatedAt: billCreated}}
			if tc.paid != nil {
				f.bills.Occurrences = []domain.BillOccurrence{{BillID: "b1", UserID: "u1", DueDate: *tc.paid}}
			}
			f.scan(t, tc.at)
			f.scan(t, tc.at.Add(time.Hour))
			wantMessages(t, f.messages(domain.NotificationBillReminder), tc.want...)
		})
	}
}

func TestScanBillReminderClampsShortMonth(t *testing.T) {
	f := newNotificationFixture(t)
	f.bills.Items = []domain.RecurringBill{{ID: "b1", UserID: "u1", Name: "Kos", Amount: 500, DueDay: 31, Frequency: domain.BillMonthly, ReminderDays: 1, Active: true, CreatedAt: billCreated}}
	f.scan(t, time.Date(2027, 2, 27, 9, 0, 0, 0, jakarta))
	wantMessages(t, f.messages(domain.NotificationBillReminder), "Tagihan Kos sebesar Rp500 jatuh tempo pada 28 Februari 2027.")
}

func TestScanBudgetThresholds(t *testing.T) {
	at := time.Date(2026, 7, 31, 23, 0, 0, 0, jakarta)
	cases := []struct {
		name             string
		allocated, spent domain.Money
		want80, wantOver []string
	}{
		{"just below 80%", 1000, 799, nil, nil},
		{"exactly 80%", 1000, 800, []string{"Pengeluaran Makanan sudah mencapai Rp800 dari alokasi Rp1.000."}, nil},
		{"exactly 100%", 1000, 1000, []string{"Pengeluaran Makanan sudah mencapai Rp1.000 dari alokasi Rp1.000."}, nil},
		{"over", 1000, 1001, nil, []string{"Pengeluaran Makanan sebesar Rp1.001 sudah melebihi alokasi Rp1.000."}},
		{"80% does not round down", 1001, 800, nil, nil},
		{"unused zero allocation", 0, 0, nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newNotificationFixture(t)
			f.budgets.ByID["bp"] = domain.BudgetPeriod{ID: "bp", UserID: "u1", Status: domain.BudgetActive, StartDate: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 7, 31, 0, 0, 0, 0, time.UTC), Allocations: []domain.BudgetAllocation{{CategoryID: "food", Amount: tc.allocated}}}
			// Local 1 July and 31 July, and one expense outside the local period.
			if tc.spent > 0 {
				f.spend("first", "", 1, time.Date(2026, 7, 1, 0, 30, 0, 0, jakarta))
				f.spend("last", "", tc.spent-1, time.Date(2026, 7, 31, 22, 0, 0, 0, jakarta))
			}
			f.spend("outside", "", 5000, time.Date(2026, 8, 1, 0, 30, 0, 0, jakarta))
			f.scan(t, at)
			f.scan(t, at.Add(30*time.Minute))
			wantMessages(t, f.messages(domain.NotificationBudget80), tc.want80...)
			wantMessages(t, f.messages(domain.NotificationBudgetExceeded), tc.wantOver...)
		})
	}
}

func TestScanDailySpending(t *testing.T) {
	// 22 July to payday 25 July is 4 days. Balance 400.000 gives 100.000 a day.
	now := time.Date(2026, 7, 22, 20, 0, 0, 0, jakarta)
	cases := []struct {
		name  string
		setup func(*notificationFixture)
		want  []string
	}{
		{"equal to the safe amount", func(f *notificationFixture) { f.spend("a", "cash", 100_000, now) }, nil},
		{"over the safe amount before spending", func(f *notificationFixture) {
			f.spend("a", "cash", 60_000, now)
			f.spend("b", "cash", 40_001, now)
		}, []string{"Pengeluaran hari ini Rp100.001 melebihi batas aman harian Rp100.000."}},
		{"no spending with a negative safe amount", func(f *notificationFixture) { f.commit(900_000) }, nil},
		{"any spending with a negative safe amount", func(f *notificationFixture) {
			f.commit(900_000)
			f.spend("a", "cash", 1, now)
		}, []string{"Pengeluaran hari ini Rp1 melebihi batas aman harian Rp0."}},
		{"yesterday does not count as today", func(f *notificationFixture) {
			f.spend("a", "cash", 200_000, time.Date(2026, 7, 21, 23, 30, 0, 0, jakarta))
		}, nil},
		// 300.000 left the savings account, so the liquid amount stays 100.000 a day.
		{"spending from an account outside the balance is not added back", func(f *notificationFixture) {
			f.spend("a", "savings", 300_000, now)
		}, []string{"Pengeluaran hari ini Rp300.000 melebihi batas aman harian Rp100.000."}},
		// 200.000 due yesterday is still owed: 200.000 / 4 = 50.000 a day.
		{"overdue bill stays reserved", func(f *notificationFixture) {
			f.bills.Items = []domain.RecurringBill{{ID: "b", UserID: "u1", Amount: 200_000, DueDay: 21, Frequency: domain.BillMonthly, Active: true, CreatedAt: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)}}
			f.spend("a", "cash", 50_001, now)
		}, []string{"Pengeluaran hari ini Rp50.001 melebihi batas aman harian Rp50.000."}},
		// Paying August first does not settle July.
		{"paying a later month first keeps this month reserved", func(f *notificationFixture) {
			f.addPaidBill(now)
			f.bills.Occurrences[0].DueDate = time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
			f.spend("a", "cash", 1, now)
		}, []string{"Pengeluaran hari ini Rp1 melebihi batas aman harian Rp0."}},
		// 200.000 reserved for the bill leaves 200.000 / 4 = 50.000 a day, before
		// and after it is paid.
		{"paid bill is neither spending nor deducted twice", func(f *notificationFixture) {
			f.addPaidBill(now)
			f.spend("a", "cash", 50_000, now)
		}, nil},
		{"spending on top of a paid bill", func(f *notificationFixture) {
			f.addPaidBill(now)
			f.spend("a", "cash", 50_001, now)
		}, []string{"Pengeluaran hari ini Rp50.001 melebihi batas aman harian Rp50.000."}},
		{"unpaid bill stays reserved", func(f *notificationFixture) {
			f.bills.Items = []domain.RecurringBill{{ID: "b", UserID: "u1", Amount: 200_000, DueDay: 24, Frequency: domain.BillMonthly, Active: true, CreatedAt: billCreated}}
			f.spend("a", "cash", 50_001, now)
		}, []string{"Pengeluaran hari ini Rp50.001 melebihi batas aman harian Rp50.000."}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newNotificationFixture(t)
			_, _ = f.accounts.Create(context.Background(), domain.FinancialAccount{ID: "cash", UserID: "u1", InitialBalance: 400_000, Spendable: true})
			_, _ = f.accounts.Create(context.Background(), domain.FinancialAccount{ID: "savings", UserID: "u1", InitialBalance: 900_000})
			tc.setup(f)
			f.scan(t, now)
			f.scan(t, now.Add(time.Hour))
			wantMessages(t, f.messages(domain.NotificationDailySpending), tc.want...)
		})
	}
}

// commit adds a goal with a monthly commitment and nothing saved yet.
func (f *notificationFixture) commit(monthly domain.Money) {
	f.goals.Items["g"] = domain.SavingGoal{ID: "g", UserID: "u1", TargetAmount: 10 * monthly, MonthlyCommitment: monthly, Status: domain.GoalActive}
}

func (f *notificationFixture) addPaidBill(at time.Time) {
	f.bills.Items = []domain.RecurringBill{{ID: "b", UserID: "u1", Amount: 200_000, DueDay: 24, Frequency: domain.BillMonthly, Active: true, CreatedAt: billCreated}}
	f.spend("bill-payment", "cash", 200_000, at)
	f.bills.Occurrences = []domain.BillOccurrence{{BillID: "b", UserID: "u1", DueDate: time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC), TransactionID: "bill-payment"}}
}

func TestScanGoalBehind(t *testing.T) {
	// Payday 25. On 25 August the cycle of 25 July through 24 August is over.
	goal := func(commitment domain.Money, starts time.Time) domain.SavingGoal {
		return domain.SavingGoal{ID: "g", UserID: "u1", Name: "Laptop", TargetAmount: 1_000_000, MonthlyCommitment: commitment, CommitmentStartsOn: starts, Status: domain.GoalActive}
	}
	july24, july25 := time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC), time.Date(2026, 7, 25, 0, 0, 0, 0, time.UTC)
	saved := func(amount domain.Money, at time.Time) domain.GoalContribution {
		return domain.GoalContribution{GoalID: "g", UserID: "u1", AccountID: "cash", Amount: amount, OccurredAt: at}
	}
	payday := time.Date(2026, 8, 25, 0, 0, 0, 0, jakarta)
	const behind = "Tabungan Laptop periode 25 Juli 2026 sampai 24 Agustus 2026 terkumpul Rp99.999 dari komitmen Rp100.000."
	cases := []struct {
		name          string
		goal          domain.SavingGoal
		at            time.Time
		contributions []domain.GoalContribution
		want          []string
	}{
		{"the cycle is not over", goal(100_000, july24), payday.Add(-time.Hour), nil, nil},
		{"a full cycle below the commitment", goal(100_000, july24), payday, []domain.GoalContribution{saved(99_999, payday.Add(-time.Second))}, []string{behind}},
		{"the commitment met", goal(100_000, july24), payday, []domain.GoalContribution{saved(99_999, time.Date(2026, 7, 25, 0, 0, 0, 0, jakarta)), saved(1, payday.Add(-time.Second))}, nil},
		{"other cycles do not make up for it", goal(100_000, july24), payday, []domain.GoalContribution{saved(99_999, wib(2026, 8, 5)), saved(500_000, time.Date(2026, 7, 24, 23, 59, 59, 0, jakarta)), saved(100_000, payday)}, []string{behind}},
		{"the commitment started in the cycle", goal(100_000, july25), payday, nil, nil},
		{"no commitment", goal(0, july24), payday, nil, nil},
		{"the target is reached", goal(100_000, july24), payday, []domain.GoalContribution{saved(1_000_000, wib(2026, 7, 1))}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newNotificationFixture(t)
			f.goals.Items["g"], f.goals.Contributions = tc.goal, tc.contributions
			f.scan(t, tc.at)
			f.scan(t, tc.at.Add(time.Minute))
			wantMessages(t, f.messages(domain.NotificationGoalBehind), tc.want...)
		})
	}

	t.Run("once for every cycle", func(t *testing.T) {
		f := newNotificationFixture(t)
		f.goals.Items["g"] = goal(100_000, july24)
		for _, at := range []time.Time{payday, payday.AddDate(0, 0, 20), payday.AddDate(0, 1, 0)} {
			f.scan(t, at)
		}
		if got := f.messages(domain.NotificationGoalBehind); len(got) != 2 {
			t.Fatalf("got %q, want one for each of two cycles", got)
		}
	})
}

func TestScanBudgetLeavesBillPaymentsOut(t *testing.T) {
	f := newNotificationFixture(t)
	at := time.Date(2026, 7, 24, 9, 0, 0, 0, jakarta)
	f.addPaidBill(at) // 200.000
	f.txs.Bills = f.bills
	payment := f.txs.ByID["bill-payment"]
	payment.CategoryID = "home"
	f.txs.ByID["bill-payment"] = payment
	_, _ = f.categories.Create(context.Background(), domain.Category{ID: "home", UserID: "u1", Kind: domain.CategoryExpense, Name: "Tempat Tinggal"})
	f.budgets.ByID["b"] = domain.BudgetPeriod{ID: "b", UserID: "u1", Status: domain.BudgetActive, StartDate: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 7, 31, 0, 0, 0, 0, time.UTC), Allocations: []domain.BudgetAllocation{{CategoryID: "home", Amount: 100_000}}}
	f.scan(t, at)
	wantMessages(t, append(f.messages(domain.NotificationBudgetExceeded), f.messages(domain.NotificationBudget80)...))
}

func TestScanWeeklySummary(t *testing.T) {
	f := newNotificationFixture(t)
	f.spend("before", "", 1, time.Date(2026, 7, 12, 23, 59, 0, 0, jakarta))
	f.spend("monday", "", 1000, time.Date(2026, 7, 13, 0, 0, 0, 0, jakarta))
	f.spend("sunday", "", 500, time.Date(2026, 7, 19, 23, 59, 0, 0, jakarta))
	f.spend("after", "", 1, time.Date(2026, 7, 20, 0, 0, 0, 0, jakarta))
	f.scan(t, time.Date(2026, 7, 19, 23, 0, 0, 0, jakarta))
	wantMessages(t, f.messages(domain.NotificationWeeklySummary))
	// Monday in Jakarta while still Sunday in UTC.
	f.scan(t, time.Date(2026, 7, 19, 17, 30, 0, 0, time.UTC))
	f.scan(t, time.Date(2026, 7, 20, 23, 0, 0, 0, jakarta))
	f.scan(t, time.Date(2026, 7, 21, 1, 0, 0, 0, jakarta))
	wantMessages(t, f.messages(domain.NotificationWeeklySummary), "Minggu lalu pemasukan kamu Rp0 dan pengeluaran kamu Rp1.500.")
}

func TestScanSkipsDisabledTypesAndInactiveUsers(t *testing.T) {
	f := newNotificationFixture(t)
	f.bills.Items = []domain.RecurringBill{{ID: "b1", UserID: "u1", Name: "Listrik", Amount: 1, DueDay: 25, Frequency: domain.BillMonthly, ReminderDays: 3, Active: true, CreatedAt: billCreated}}
	at := time.Date(2026, 7, 23, 9, 0, 0, 0, jakarta)
	prefs := domain.DefaultNotificationPreferences()
	prefs.BillReminder = false
	if _, err := f.svc.UpdatePreferences(context.Background(), "u1", prefs); err != nil {
		t.Fatal(err)
	}
	f.scan(t, at)
	wantMessages(t, f.messages(domain.NotificationBillReminder))

	delete(f.repo.Prefs, "u1")
	user := f.users.ByID["u1"]
	user.Status = domain.UserStatusDeletionPending
	f.users.ByID["u1"] = user
	f.scan(t, at)
	if len(f.repo.Items) != 0 {
		t.Fatalf("inactive user was notified: %+v", f.repo.Items)
	}
}

func TestInboxPaginationReadStateAndOwnership(t *testing.T) {
	f := newNotificationFixture(t)
	ctx := context.Background()
	base := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	for i, id := range []string{"n1", "n2", "n3"} {
		_ = f.repo.Add(ctx, domain.Notification{ID: id, UserID: "u1", DedupeKey: id, CreatedAt: base.Add(time.Duration(i) * time.Hour)})
	}
	first, err := f.svc.List(ctx, "u1", domain.Page{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 2 || first.Items[0].ID != "n3" || first.NextCursor != "n2" || first.UnreadCount != 3 {
		t.Fatalf("unexpected first page: %+v", first)
	}
	second, err := f.svc.List(ctx, "u1", domain.Page{Limit: 2, Cursor: first.NextCursor})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 1 || second.Items[0].ID != "n1" || second.NextCursor != "" {
		t.Fatalf("unexpected second page: %+v", second)
	}
	if _, err := f.svc.MarkRead(ctx, "u1", "n1"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.MarkRead(ctx, "u2", "n2"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected another user's notification to be hidden, got %v", err)
	}
}

// Saving from a salary that came early counts for the cycle it is meant for.
func TestScanGoalAfterAnEarlySalary(t *testing.T) {
	for name, want := range map[string]int{"salary": 0, "gift": 1} {
		t.Run(name, func(t *testing.T) {
			f := newNotificationFixture(t)
			early := wib(2026, 7, 22)
			category := map[string]string{"salary": "00000000-0000-4000-8000-000000000001"}[name]
			_, _ = f.txs.Create(context.Background(), domain.Transaction{ID: "t", UserID: "u1", Type: domain.TransactionIncome, CategoryID: category, Amount: 1, OccurredAt: early, IdempotencyKey: "t"})
			f.goals.Items["g"] = domain.SavingGoal{ID: "g", UserID: "u1", Name: "Laptop", TargetAmount: 1_000_000, MonthlyCommitment: 100_000, CommitmentStartsOn: wib(2026, 7, 1), Status: domain.GoalActive}
			f.goals.Contributions = []domain.GoalContribution{{GoalID: "g", UserID: "u1", AccountID: "cash", Amount: 100_000, OccurredAt: early}}
			f.scan(t, wib(2026, 8, 25))
			if got := f.messages(domain.NotificationGoalBehind); len(got) != want {
				t.Errorf("got %v, want %d", got, want)
			}
		})
	}
}
