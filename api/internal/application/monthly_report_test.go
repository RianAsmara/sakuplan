package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

func TestCashFlowGroupedByMonthFillsEmptyMonths(t *testing.T) {
	svc, _, _, categories, txs, _, _, _ := reportingFixture(time.Date(2026, 7, 15, 12, 0, 0, 0, time.UTC))
	expenseCategory(categories, "c1", "Food")
	expenseTxn(txs, "t1", "u1", "c1", 100, time.Date(2026, 1, 31, 23, 0, 0, 0, time.UTC))
	expenseTxn(txs, "t2", "u1", "c1", 200, time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	expenseTxn(txs, "t3", "u1", "c1", 300, time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC))

	// Starting on the 31st checks that stepping by month does not skip February.
	got, err := svc.CashFlow(context.Background(), domain.User{ID: "u1"}, application.CashFlowInput{
		Start: time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC), End: time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC), GroupBy: "month",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.Money{100, 0, 500, 0}
	if len(got.Trend) != len(want) {
		t.Fatalf("expected %d buckets, got %+v", len(want), got.Trend)
	}
	for i, expenses := range want {
		p := got.Trend[i]
		if start := time.Date(2026, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC); !p.BucketStart.Equal(start) || p.Expenses != expenses || p.Net != -expenses {
			t.Fatalf("bucket %d: want %v with %d, got %+v", i, start, expenses, p)
		}
	}
}
