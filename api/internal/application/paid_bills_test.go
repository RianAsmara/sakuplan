package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/testkit"
)

func TestPaidBillIsNotDeductedTwiceFromSafeToSpend(t *testing.T) {
	ctx := context.Background()
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 5, 9, 0, 0, 0, jakarta)
	svc, planning, accounts, _, _, _, bills, _ := reportingFixture(now)
	_, _ = accounts.Create(ctx, domain.FinancialAccount{ID: "a1", UserID: "u1", Spendable: true, InitialBalance: 1_000_000})
	bills.Items = []domain.RecurringBill{{ID: "bill1", UserID: "u1", Name: "Listrik", Amount: 150_000, DueDay: 10, Frequency: domain.BillMonthly, AccountID: "a1", Active: true, CreatedAt: now}}
	user := domain.User{ID: "u1", Payday: 25, Timezone: "Asia/Jakarta"}

	before, err := planning.SafeToSpend(ctx, user, now)
	if err != nil {
		t.Fatal(err)
	}
	if before.UpcomingBills != 150_000 || before.UntilPayday != 850_000 {
		t.Fatalf("expected the unpaid bill to be reserved, got %+v", before)
	}

	billService := application.NewBillService(bills, accounts, testkit.NewCategories(), testkit.NewTransactions(accounts), &testkit.Audits{}, testkit.UOW{}, testkit.Clock{Time: now}, &testkit.IDs{})
	if _, err = billService.MarkPaid(ctx, "u1", application.MarkBillPaidInput{BillID: "bill1", DueDate: time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC), IdempotencyKey: "pay-aug-2026"}); err != nil {
		t.Fatal(err)
	}

	after, err := planning.SafeToSpend(ctx, user, now)
	if err != nil {
		t.Fatal(err)
	}
	if after.UpcomingBills != 0 || after.UntilPayday != before.UntilPayday {
		t.Fatalf("paying a reserved bill must not change safe-to-spend: before %+v, after %+v", before, after)
	}
	dashboard, err := svc.Dashboard(ctx, user, now)
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 9, 10, 0, 0, 0, 0, jakarta); dashboard.UpcomingBill == nil || !dashboard.UpcomingBill.DueDate.Equal(want) {
		t.Fatalf("expected the next upcoming bill on %v, got %+v", want, dashboard.UpcomingBill)
	}
}

func TestMarkBillPaidRejectsADateTheBillIsNotDueOn(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 8, 5, 2, 0, 0, 0, time.UTC)
	_, _, accounts, _, _, _, bills, _ := reportingFixture(now)
	_, _ = accounts.Create(ctx, domain.FinancialAccount{ID: "a1", UserID: "u1", InitialBalance: 500_000})
	bills.Items = []domain.RecurringBill{{ID: "bill1", UserID: "u1", Amount: 150_000, DueDay: 10, Frequency: domain.BillMonthly, AccountID: "a1", Active: true, CreatedAt: now}}
	svc := application.NewBillService(bills, accounts, testkit.NewCategories(), testkit.NewTransactions(accounts), &testkit.Audits{}, testkit.UOW{}, testkit.Clock{Time: now}, &testkit.IDs{})
	for _, due := range []time.Time{time.Date(2026, 8, 11, 0, 0, 0, 0, time.UTC), time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC)} {
		if _, err := svc.MarkPaid(ctx, "u1", application.MarkBillPaidInput{BillID: "bill1", DueDate: due, IdempotencyKey: "pay-wrong-day", Timezone: "Asia/Jakarta"}); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("%v: expected invalid input, got %v", due, err)
		}
	}
	if balance, _ := accounts.Balance(ctx, "u1", "a1"); balance != 500_000 {
		t.Fatalf("a rejected payment moved money: %d", balance)
	}
}

// The app sends the due date as an instant: local midnight, converted to UTC.
func TestMarkBillPaidStoresTheDueDayInTheUserTimezone(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 8, 5, 2, 0, 0, 0, time.UTC)
	_, _, accounts, _, _, _, bills, _ := reportingFixture(now)
	_, _ = accounts.Create(ctx, domain.FinancialAccount{ID: "a1", UserID: "u1"})
	bills.Items = []domain.RecurringBill{{ID: "bill1", UserID: "u1", Amount: 150_000, DueDay: 10, Frequency: domain.BillMonthly, AccountID: "a1", Active: true, CreatedAt: now}}
	svc := application.NewBillService(bills, accounts, testkit.NewCategories(), testkit.NewTransactions(accounts), &testkit.Audits{}, testkit.UOW{}, testkit.Clock{Time: now}, &testkit.IDs{})

	got, err := svc.MarkPaid(ctx, "u1", application.MarkBillPaidInput{BillID: "bill1", DueDate: time.Date(2026, 8, 9, 17, 0, 0, 0, time.UTC), IdempotencyKey: "pay-aug-2026", Timezone: "Asia/Jakarta"})
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC); !got.DueDate.Equal(want) {
		t.Fatalf("expected due date %v, got %v", want, got.DueDate)
	}
}
