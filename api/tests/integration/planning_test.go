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

func TestPostgresPlanningSkipsPaidBills(t *testing.T) {
	store, cleanup := startPostgres(t)
	defer cleanup()

	ctx := context.Background()
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 5, 9, 0, 0, 0, jakarta)
	clock := fixedClock{now: now}
	ids := system.NewIDGenerator()
	accounts := postgres.NewAccountRepo(store)
	categories := postgres.NewCategoryRepo(store)
	bills := postgres.NewBillRepo(store)
	user := createUser(t, postgres.NewUserRepo(store), ids, now)

	cash, err := accounts.Create(ctx, domain.FinancialAccount{ID: ids.New(), UserID: user.ID, Name: "Cash", Type: domain.AccountCash, Currency: "IDR", InitialBalance: 1_000_000, Spendable: true, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	const utilities = "00000000-0000-4000-8000-000000000103"
	newBill := func(name string, amount domain.Money, dueDay int, frequency domain.BillFrequency) domain.RecurringBill {
		t.Helper()
		bill, createErr := bills.Create(ctx, domain.RecurringBill{ID: ids.New(), UserID: user.ID, Name: name, Amount: amount, DueDay: dueDay, Frequency: frequency, CategoryID: utilities, AccountID: cash.ID, Active: true, CreatedAt: now, UpdatedAt: now})
		if createErr != nil {
			t.Fatal(createErr)
		}
		return bill
	}
	electricity := newBill("Listrik", 150_000, 10, domain.BillMonthly)
	internet := newBill("Internet", 300_000, 20, domain.BillMonthly)

	billService := application.NewBillService(bills, accounts, categories, postgres.NewTransactionRepo(store), postgres.NewAuditRepo(store), store, clock, ids)
	planning := application.NewPlanningService(accounts, postgres.NewBudgetRepo(store), bills, postgres.NewGoalRepo(store), postgres.NewTransactionRepo(store), clock)

	before, err := planning.SafeToSpend(ctx, user, now)
	if err != nil {
		t.Fatal(err)
	}
	if before.UpcomingBills != 450_000 {
		t.Fatalf("expected both unpaid bills to be reserved, got %+v", before)
	}
	// Pay September ahead of August: only the paid period may be skipped, so the
	// check cannot rely on the latest paid due date.
	pay := func(bill domain.RecurringBill, due time.Time, key string) {
		t.Helper()
		if _, payErr := billService.MarkPaid(ctx, user.ID, application.MarkBillPaidInput{BillID: bill.ID, DueDate: due, IdempotencyKey: key, Timezone: user.Timezone}); payErr != nil {
			t.Fatal(payErr)
		}
	}
	pay(electricity, time.Date(2026, 9, 10, 0, 0, 0, 0, time.UTC), "pay-electricity-sep")
	partly, err := planning.SafeToSpend(ctx, user, now)
	if err != nil {
		t.Fatal(err)
	}
	if partly.UpcomingBills != 450_000 {
		t.Fatalf("paying September must keep August reserved, got %d", partly.UpcomingBills)
	}

	pay(electricity, time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC), "pay-electricity-aug")
	after, err := planning.SafeToSpend(ctx, user, now)
	if err != nil {
		t.Fatal(err)
	}
	if after.UpcomingBills != 300_000 {
		t.Fatalf("expected only the unpaid bill to be reserved, got %+v", after)
	}
	reporting := application.NewReportingService(accounts, postgres.NewBudgetRepo(store), bills, postgres.NewGoalRepo(store), categories, postgres.NewTransactionRepo(store), planning, clock)
	nextDue := func() (string, time.Time) {
		t.Helper()
		dashboard, dashboardErr := reporting.Dashboard(ctx, user, now)
		if dashboardErr != nil {
			t.Fatal(dashboardErr)
		}
		return dashboard.UpcomingBill.Name, dashboard.UpcomingBill.DueDate
	}
	next, due := nextDue()
	if next != "Internet" || due.Format(time.DateOnly) != "2026-08-20" {
		t.Fatalf("expected Internet on 2026-08-20, got %s on %v", next, due)
	}
	pay(internet, due, "pay-internet-aug")
	next, due = nextDue()
	if next != "Internet" || due.Format(time.DateOnly) != "2026-09-20" {
		t.Fatalf("expected Internet to move on to 2026-09-20, got %s on %v", next, due)
	}
}
