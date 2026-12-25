package domain

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestUnpaidOccurrences(t *testing.T) {
	jakarta := time.FixedZone("WIB", 7*3600)
	day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }
	monthly := func(dueDay int, created time.Time, paid ...time.Time) RecurringBill {
		return RecurringBill{Frequency: BillMonthly, DueDay: dueDay, CreatedAt: created, PaidDueDates: paid}
	}
	at := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 9, 0, 0, 0, jakarta) }

	tests := []struct {
		name    string
		bill    RecurringBill
		through time.Time
		want    []string
	}{
		{"due today counts", monthly(5, at(2026, 8, 5)), day(2026, 8, 25), []string{"2026-08-05"}},
		{"both ends are included", monthly(5, at(2026, 8, 5)), day(2026, 9, 5), []string{"2026-08-05", "2026-09-05"}},
		{"nothing before the first due day", monthly(26, at(2026, 8, 5)), day(2026, 8, 25), nil},
		{"every overdue month counts", monthly(20, at(2026, 6, 1)), day(2026, 8, 25), []string{"2026-06-20", "2026-07-20", "2026-08-20"}},
		{"a due day before the creation day starts next month", monthly(3, at(2026, 8, 5)), day(2026, 9, 25), []string{"2026-09-03"}},
		{"the creation day is the user's, not UTC's", monthly(4, time.Date(2026, 8, 5, 1, 0, 0, 0, jakarta)), day(2026, 8, 25), nil},
		{"paid dates are left out", monthly(20, at(2026, 6, 1), day(2026, 7, 20)), day(2026, 8, 25), []string{"2026-06-20", "2026-08-20"}},
		{"paying a later month first keeps the earlier one", monthly(20, at(2026, 7, 1), day(2026, 8, 20)), day(2026, 8, 25), []string{"2026-07-20"}},
		{"the 31st moves to the end of short months and back", monthly(31, at(2027, 1, 31)), day(2027, 4, 30), []string{"2027-01-31", "2027-02-28", "2027-03-31", "2027-04-30"}},
		{"the 29th in a leap year", monthly(30, at(2028, 2, 1)), day(2028, 2, 29), []string{"2028-02-29"}},
		{"across the new year", monthly(10, at(2026, 11, 15)), day(2027, 1, 10), []string{"2026-12-10", "2027-01-10"}},
		{"weekly from the creation day", RecurringBill{Frequency: BillWeekly, CreatedAt: at(2026, 8, 5), PaidDueDates: []time.Time{day(2026, 8, 12)}}, day(2026, 8, 25), []string{"2026-08-05", "2026-08-19"}},
		{"yearly from the first due day", RecurringBill{Frequency: BillYearly, DueDay: 3, CreatedAt: at(2026, 8, 5)}, day(2028, 9, 2), []string{"2026-09-03", "2027-09-03"}},
		{"yearly on 29 February", RecurringBill{Frequency: BillYearly, DueDay: 29, CreatedAt: at(2028, 2, 1)}, day(2032, 2, 29), []string{"2028-02-29", "2029-02-28", "2030-02-28", "2031-02-28", "2032-02-29"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, due := range tt.bill.UnpaidOccurrences(tt.through, jakarta) {
				got = append(got, due.Format(time.DateOnly))
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNextUnpaidOccurrenceLooksPastBillsPaidAhead(t *testing.T) {
	day := func(m time.Month) time.Time { return time.Date(2026, m, 10, 0, 0, 0, 0, time.UTC) }
	bill := RecurringBill{Frequency: BillMonthly, DueDay: 10, CreatedAt: day(1)}
	for month := range 14 {
		bill.PaidDueDates = append(bill.PaidDueDates, day(time.Month(month+1)))
	}
	if got, want := bill.NextUnpaidOccurrence(time.UTC), day(15); !got.Equal(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	bill.PaidDueDates = bill.PaidDueDates[1:]
	if got, want := bill.NextUnpaidOccurrence(time.UTC), day(1); !got.Equal(want) {
		t.Fatalf("the oldest unpaid date comes first: got %v, want %v", got, want)
	}
}

func TestIsOccurrence(t *testing.T) {
	bill := RecurringBill{Frequency: BillMonthly, DueDay: 31, CreatedAt: time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)}
	for date, want := range map[string]bool{"2026-08-31": true, "2026-09-30": true, "2026-09-29": false, "2026-10-30": false, "2026-07-31": false, "2027-02-28": true} {
		due, err := time.Parse(time.DateOnly, date)
		if err != nil {
			t.Fatal(err)
		}
		if got := bill.IsOccurrence(due, time.UTC); got != want {
			t.Errorf("%s: got %v, want %v", date, got, want)
		}
	}
}

// A due date comes from the client. Checking one must not walk the schedule all
// the way there, and has to agree with walking it.
func TestOccurrencesFarFromTheCreationDay(t *testing.T) {
	created := time.Date(2026, 1, 31, 9, 0, 0, 0, time.UTC)
	for _, frequency := range []BillFrequency{BillWeekly, BillMonthly, BillYearly} {
		for _, dueDay := range []int{1, 30, 31} {
			bill := RecurringBill{Frequency: frequency, DueDay: dueDay, CreatedAt: created}
			all := bill.Occurrences(time.Time{}, created.AddDate(9, 0, 0), time.UTC)
			for day := CalendarDate(created).AddDate(0, 0, -40); day.Before(created.AddDate(9, 0, 0)); day = day.AddDate(0, 0, 1) {
				if got, want := bill.IsOccurrence(day, time.UTC), slices.ContainsFunc(all, day.Equal); got != want {
					t.Fatalf("%s due %d on %s: got %v, want %v", frequency, dueDay, day.Format(time.DateOnly), got, want)
				}
			}
			far := time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)
			steps := 0
			for due := range bill.schedule(far, time.UTC) {
				if steps++; !due.Before(far) {
					break
				}
			}
			if steps > 3 {
				t.Errorf("%s due %d: %d steps to reach the year 9999", frequency, dueDay, steps)
			}
		}
	}
}

func TestDueDatesWhileABillWasStoppedAreNotOwed(t *testing.T) {
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 0, 0, 0, 0, time.UTC) }
	const due = "2026-06-10 2026-07-10 2026-08-10 2026-09-10 2026-10-10"
	cases := []struct {
		name   string
		pauses []BillPause
		paid   []time.Time
		want   string
	}{
		{"never stopped", nil, nil, due},
		{"earlier unpaid ones stay owed", []BillPause{{day(7, 20), day(9, 20)}}, nil, "2026-06-10 2026-07-10 2026-10-10"},
		{"the day it was stopped still counts", []BillPause{{day(7, 10), day(8, 9)}}, nil, due},
		{"so does the day it was started again", []BillPause{{day(7, 11), day(8, 10)}}, nil, due},
		{"the days next to those do not", []BillPause{{day(7, 9), day(8, 11)}}, nil, "2026-06-10 2026-09-10 2026-10-10"},
		{"stopped and started on one day", []BillPause{{day(7, 10), day(7, 10)}}, nil, due},
		{"stopped twice", []BillPause{{day(6, 9), day(6, 11)}, {day(8, 1), day(8, 31)}}, nil, "2026-07-10 2026-09-10 2026-10-10"},
		{"paid ones are not owed anyway", []BillPause{{day(7, 20), day(9, 20)}}, []time.Time{day(6, 10), day(8, 10)}, "2026-07-10 2026-10-10"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			bill := RecurringBill{Active: true, DueDay: 10, CreatedAt: day(6, 1), Pauses: tt.pauses, PaidDueDates: tt.paid}
			var got []string
			for _, d := range bill.UnpaidOccurrences(day(10, 31), time.UTC) {
				got = append(got, d.Format(time.DateOnly))
			}
			if joined := strings.Join(got, " "); joined != tt.want {
				t.Fatalf("got %s, want %s", joined, tt.want)
			}
		})
	}

	// A payment made ahead for a date that was then skipped still took money.
	bill := RecurringBill{Active: true, DueDay: 10, CreatedAt: day(6, 1), Pauses: []BillPause{{day(7, 20), day(9, 20)}}, PaidDueDates: []time.Time{day(8, 10)}}
	if got := len(bill.CommittedDates(day(7, 1), day(9, 30), time.UTC)); got != 2 {
		t.Errorf("active: got %d committed dates, want July and August", got)
	}
	bill.Active = false
	if got := len(bill.CommittedDates(day(7, 1), day(9, 30), time.UTC)); got != 1 {
		t.Errorf("stopped: got %d committed dates, want only the paid one", got)
	}
}

func TestFirstDueDate(t *testing.T) {
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 0, 0, 0, 0, time.UTC) }
	cases := []struct {
		name   string
		dueDay int
		first  time.Time
		paid   []time.Time
		want   string
	}{
		{"from the day it was added", 10, time.Time{}, nil, "2026-08-10 2026-09-10"},
		{"overdue", 10, day(6, 10), nil, "2026-06-10 2026-07-10 2026-08-10 2026-09-10"},
		{"overdue, one of them paid", 10, day(6, 10), []time.Time{day(6, 10)}, "2026-07-10 2026-08-10 2026-09-10"},
		{"the next one is paid already", 10, day(9, 10), nil, "2026-09-10"},
		{"moved to the end of a short month", 31, day(6, 30), nil, "2026-06-30 2026-07-31 2026-08-31"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			bill := RecurringBill{Active: true, DueDay: tt.dueDay, CreatedAt: day(8, 5), FirstDueDate: tt.first, PaidDueDates: tt.paid}
			var got []string
			for _, d := range bill.UnpaidOccurrences(day(9, 25), time.UTC) {
				got = append(got, d.Format(time.DateOnly))
			}
			if joined := strings.Join(got, " "); joined != tt.want {
				t.Errorf("got %s, want %s", joined, tt.want)
			}
		})
	}
}
