package domain

import (
	"testing"
	"time"
)

func TestNextUnpaidOccurrence(t *testing.T) {
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 0, 0, 0, 0, time.UTC) }
	paidOn := func(m time.Month, d int) *time.Time { v := day(m, d); return &v }
	noon := day(8, 5).Add(12 * time.Hour)

	tests := []struct {
		name     string
		bill     RecurringBill
		from, to time.Time
		paid     map[string]bool
		want     time.Time
		found    bool
	}{
		{"monthly unpaid", RecurringBill{Frequency: BillMonthly, DueDay: 10}, noon, day(8, 25), nil, day(8, 10), true},
		{"monthly paid, none left in range", RecurringBill{Frequency: BillMonthly, DueDay: 10}, noon, day(8, 25), map[string]bool{"2026-08-10": true}, time.Time{}, false},
		{"monthly paid moves to the next month", RecurringBill{Frequency: BillMonthly, DueDay: 10}, noon, day(12, 1), map[string]bool{"2026-08-10": true}, day(9, 10), true},
		{"monthly clamps to the end of a short month", RecurringBill{Frequency: BillMonthly, DueDay: 31}, day(9, 1), day(10, 31), nil, day(9, 30), true},
		{"weekly never paid is due immediately", RecurringBill{Frequency: BillWeekly}, noon, day(8, 25), nil, noon, true},
		{"weekly paid stays paid on the following days", RecurringBill{Frequency: BillWeekly, LastPaidDueDate: paidOn(8, 4)}, noon, day(8, 10), map[string]bool{"2026-08-04": true}, time.Time{}, false},
		{"weekly paid is due a week later", RecurringBill{Frequency: BillWeekly, LastPaidDueDate: paidOn(8, 4)}, noon, day(8, 25), nil, day(8, 11), true},
		{"yearly paid is not due the next month", RecurringBill{Frequency: BillYearly, DueDay: 10, LastPaidDueDate: paidOn(8, 10)}, day(8, 11), day(9, 25), nil, time.Time{}, false},
		{"yearly paid is due a year later", RecurringBill{Frequency: BillYearly, DueDay: 10, LastPaidDueDate: paidOn(8, 10)}, day(8, 11), day(8, 11).AddDate(1, 0, 0), nil, day(8, 10).AddDate(1, 0, 0), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := tt.bill.NextUnpaidOccurrence(tt.from, tt.to, tt.paid)
			if found != tt.found || (found && !got.Equal(tt.want)) {
				t.Fatalf("got %v %v, want %v %v", got, found, tt.want, tt.found)
			}
		})
	}
}
