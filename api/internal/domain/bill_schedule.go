package domain

import (
	"slices"
	"time"
)

// A bill's schedule is a list of calendar dates, written as midnight UTC like
// date columns are read back. location is the user's; it decides on which day
// the bill was created. Nothing is owed before that day, or before
// FirstDueDate when it is set; "start" below is that one or else the creation day.
//
//   - monthly: the due day of every month
//   - yearly: the first such date, then the same month every year
//   - weekly: the start day, then every seven days
//
// Unpaid dates while the bill was stopped are left out. The day it was stopped
// and the day it was started again still count, so stopping and starting on one
// day changes nothing.
//
// A due day the month does not have moves to the month's last day. Weekly and
// yearly bills cannot be created yet; they store no weekday or month, so the
// start day is their anchor.

// Occurrences lists the due dates in [from, through], paid or not.
func (b RecurringBill) Occurrences(from, through time.Time, location *time.Location) []time.Time {
	from, through = CalendarDate(from), CalendarDate(through)
	var out []time.Time
	for due := range b.schedule(from, location) {
		if due.After(through) {
			break
		}
		if !due.Before(from) {
			out = append(out, due)
		}
	}
	return out
}

// UnpaidOccurrences lists every unpaid due date up to and including through,
// oldest first. Overdue dates are part of it.
func (b RecurringBill) UnpaidOccurrences(through time.Time, location *time.Location) []time.Time {
	return slices.DeleteFunc(b.Occurrences(time.Time{}, through, location), b.paid)
}

// NextUnpaidOccurrence is the oldest unpaid due date. It may be in the past.
func (b RecurringBill) NextUnpaidOccurrence(location *time.Location) time.Time {
	for due := range b.schedule(time.Time{}, location) {
		if !b.paid(due) {
			return due
		}
	}
	return time.Time{} // unreachable: a schedule never ends
}

// FirstOccurrence is the first due date, whether paid or not.
func (b RecurringBill) FirstOccurrence(location *time.Location) time.Time {
	for due := range b.calendar(time.Time{}, location) {
		return due
	}
	return time.Time{} // unreachable: a schedule never ends
}

// CommittedDates lists the due dates in [from, through] that take up money of
// that period: all of an active bill, and those already paid of a stopped one.
func (b RecurringBill) CommittedDates(from, through time.Time, location *time.Location) []time.Time {
	dates := b.Occurrences(from, through, location)
	if !b.Active {
		dates = slices.DeleteFunc(dates, func(due time.Time) bool { return !b.paid(due) })
	}
	return dates
}

func (b RecurringBill) IsOccurrence(due time.Time, location *time.Location) bool {
	return len(b.Occurrences(due, due, location)) == 1
}

func (b RecurringBill) paid(due time.Time) bool {
	return slices.ContainsFunc(b.PaidDueDates, func(p time.Time) bool { return CalendarDate(p).Equal(due) })
}

func (b RecurringBill) skipped(due time.Time) bool {
	return slices.ContainsFunc(b.Pauses, func(p BillPause) bool {
		return due.After(CalendarDate(p.StoppedOn)) && due.Before(CalendarDate(p.ResumedOn))
	}) && !b.paid(due)
}

// schedule yields the due dates in order, without end.
func (b RecurringBill) schedule(from time.Time, location *time.Location) func(yield func(time.Time) bool) {
	return func(yield func(time.Time) bool) {
		for due := range b.calendar(from, location) {
			if !b.skipped(due) && !yield(due) {
				return
			}
		}
	}
}

// calendar is the schedule as if the bill was never stopped. It skips ahead to
// about from, so the cost of a range does not depend on how far away it is.
func (b RecurringBill) calendar(from time.Time, location *time.Location) func(yield func(time.Time) bool) {
	return func(yield func(time.Time) bool) {
		start := CalendarDate(b.CreatedAt.In(location))
		if !b.FirstDueDate.IsZero() {
			start = CalendarDate(b.FirstDueDate)
		}
		if b.Frequency == BillWeekly {
			weeks := max(0, int((from.Unix()-start.Unix())/(7*24*60*60)))
			for due := start.AddDate(0, 0, 7*weeks); yield(due); due = due.AddDate(0, 0, 7) {
			}
			return
		}
		step := time.Month(1)
		if b.Frequency == BillYearly {
			step = 12
		}
		month := start.Month()
		if DateWithClampedDay(start.Year(), month, b.DueDay).Before(start) {
			month++
		}
		if ahead := time.Month((from.Year()-start.Year())*12) + from.Month() - month; ahead > 0 {
			month += ahead / step * step
		}
		for yield(DateWithClampedDay(start.Year(), month, b.DueDay)) {
			month += step
		}
	}
}

// CalendarDate drops time and zone, matching how date columns are read back.
// Two calendar dates compare as dates, whatever zone they came from.
func CalendarDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// DateWithClampedDay is a calendar date. A day the month does not have moves to
// the month's last day. Months past December continue into the next year.
func DateWithClampedDay(year int, month time.Month, day int) time.Time {
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return time.Date(year, month, min(day, last), 0, 0, 0, 0, time.UTC)
}
