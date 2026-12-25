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

func TestMarkBillPaidIsIdempotent(t *testing.T) {
	accounts := testkit.NewAccounts()
	_, _ = accounts.Create(context.Background(), domain.FinancialAccount{ID: "a1", UserID: "u1", InitialBalance: 1_000_000, Spendable: true})
	bills := &testkit.Bills{Items: []domain.RecurringBill{
		{ID: "b1", UserID: "u1", Name: "Iuran RT", Amount: 150_000, DueDay: 5, Frequency: domain.BillMonthly, CategoryID: "c1", AccountID: "a1", Active: true, CreatedAt: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)},
	}}
	txs := testkit.NewTransactions(accounts)
	svc := application.NewBillService(bills, accounts, testkit.NewCategories(), txs, &testkit.Audits{}, testkit.UOW{}, testkit.Clock{Time: time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)}, &testkit.IDs{})

	dueDate := time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)
	input := application.MarkBillPaidInput{BillID: "b1", DueDate: dueDate, IdempotencyKey: "bill-pay-key"}
	first, err := svc.MarkPaid(context.Background(), "u1", input)
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.MarkPaid(context.Background(), "u1", input)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID {
		t.Fatal("retry must return original occurrence")
	}
	balance, _ := accounts.Balance(context.Background(), "u1", "a1")
	if balance != 850_000 {
		t.Fatalf("retry changed balance: %d", balance)
	}

	input.DueDate = time.Date(2026, 9, 5, 0, 0, 0, 0, time.UTC)
	if _, err := svc.MarkPaid(context.Background(), "u1", input); !errors.Is(err, domain.ErrIdempotencyConflict) {
		t.Fatalf("expected idempotency conflict, got %v", err)
	}
}

func TestMarkBillPaidRejectsDuplicatePeriodUnderNewKey(t *testing.T) {
	accounts := testkit.NewAccounts()
	_, _ = accounts.Create(context.Background(), domain.FinancialAccount{ID: "a1", UserID: "u1", InitialBalance: 1_000_000, Spendable: true})
	bills := &testkit.Bills{Items: []domain.RecurringBill{
		{ID: "b1", UserID: "u1", Name: "Iuran RT", Amount: 150_000, DueDay: 5, Frequency: domain.BillMonthly, CategoryID: "c1", AccountID: "a1", Active: true, CreatedAt: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)},
	}}
	txs := testkit.NewTransactions(accounts)
	svc := application.NewBillService(bills, accounts, testkit.NewCategories(), txs, &testkit.Audits{}, testkit.UOW{}, testkit.Clock{Time: time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)}, &testkit.IDs{})

	dueDate := time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)
	if _, err := svc.MarkPaid(context.Background(), "u1", application.MarkBillPaidInput{BillID: "b1", DueDate: dueDate, IdempotencyKey: "pay-key-1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.MarkPaid(context.Background(), "u1", application.MarkBillPaidInput{BillID: "b1", DueDate: dueDate, IdempotencyKey: "pay-key-2"}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected conflict paying the same period twice under a different key, got %v", err)
	}
}

func TestFirstDueDateIsChecked(t *testing.T) {
	ctx, user := context.Background(), domain.User{ID: "u1", Timezone: "Asia/Jakarta"}
	accounts, categories := testkit.NewAccounts(), testkit.NewCategories()
	_, _ = accounts.Create(ctx, domain.FinancialAccount{ID: "a1", UserID: "u1"})
	_, _ = categories.Create(ctx, domain.Category{ID: "c1", UserID: "u1", Kind: domain.CategoryExpense})
	clock := testkit.Clock{Time: time.Date(2026, 8, 4, 17, 0, 0, 0, time.UTC)} // 5 August in Jakarta
	svc := application.NewBillService(&testkit.Bills{}, accounts, categories, testkit.NewTransactions(accounts), &testkit.Audits{}, testkit.UOW{}, clock, &testkit.IDs{})
	for _, tt := range []struct {
		first  string
		dueDay int
		want   error
	}{
		{"2026-07-10", 10, nil},
		{"2026-09-10", 10, nil},
		{"2026-06-30", 31, nil},
		{"2026-07-11", 10, domain.ErrInvalidInput}, // not a due day
		{"2026-07-30", 31, domain.ErrInvalidInput}, // July has a 31st
		{"2025-08-04", 4, nil},                     // 366 days back
		{"2025-08-03", 3, domain.ErrInvalidInput},
		{"2027-08-06", 6, nil}, // 366 days ahead
		{"2027-08-07", 7, domain.ErrInvalidInput},
	} {
		first, err := time.Parse(time.DateOnly, tt.first)
		if err != nil {
			t.Fatal(err)
		}
		bill, err := svc.Create(ctx, user, domain.RecurringBill{Name: "Kos", Amount: 1, DueDay: tt.dueDay, CategoryID: "c1", AccountID: "a1", FirstDueDate: first})
		if !errors.Is(err, tt.want) {
			t.Errorf("%s on day %d: got %v, want %v", tt.first, tt.dueDay, err, tt.want)
		} else if err == nil && !bill.FirstOccurrence(time.UTC).Equal(first) {
			t.Errorf("%s: the first due date became %s", tt.first, bill.FirstOccurrence(time.UTC))
		}
	}
}
