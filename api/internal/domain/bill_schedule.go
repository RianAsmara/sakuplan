package domain

import "time"

// NextUnpaidOccurrence returns the bill's first due date within [from, to] that
// has not been paid. paid holds the due dates already paid, as YYYY-MM-DD.
//
// Weekly and yearly bills store no weekday or month, so the latest payment is
// their only anchor: the next one is due a whole period after it. Until a first
// payment exists, a weekly bill is due at from and a yearly one on its due day.
func (b RecurringBill) NextUnpaidOccurrence(from, to time.Time, paid map[string]bool) (time.Time, bool) {
	if b.Frequency == BillWeekly {
		due := from
		if b.LastPaidDueDate != nil {
			y, m, d := b.LastPaidDueDate.Date()
			due = time.Date(y, m, d+7, 0, 0, 0, 0, from.Location())
			for due.Before(from) {
				due = due.AddDate(0, 0, 7)
			}
		}
		return due, !due.After(to)
	}
	for cursor := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, from.Location()); !cursor.After(to); cursor = cursor.AddDate(0, 1, 0) {
		last := cursor.AddDate(0, 1, -1).Day()
		due := cursor.AddDate(0, 0, min(b.DueDay, last)-1)
		if due.Before(from) || due.After(to) || paid[due.Format(time.DateOnly)] {
			continue
		}
		if b.Frequency == BillYearly && b.LastPaidDueDate != nil && monthsBetween(*b.LastPaidDueDate, due) < 12 {
			continue
		}
		return due, true
	}
	return time.Time{}, false
}

func monthsBetween(from, to time.Time) int {
	return (to.Year()-from.Year())*12 + int(to.Month()) - int(from.Month())
}
