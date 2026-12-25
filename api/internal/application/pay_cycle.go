package application

import (
	"context"
	"time"

	"github.com/sakuplan/api/internal/domain"
)

const (
	salaryCategory = "00000000-0000-4000-8000-000000000001"
	// maxDaysOffPayday is how early or late the money of a payday can be.
	maxDaysOffPayday = 7
)

// payCycle is the time one salary has to last. All are calendar dates.
type payCycle struct {
	// start is the payday, or the day its salary came in early.
	start time.Time
	// payday is the one the cycle belongs to, and next the one after it.
	payday, next time.Time
}

func (c payCycle) early() bool { return c.start.Before(c.payday) }

// payCycles finds the cycle a user is in (docs/FINANCIAL_RULES.md, "Early salary").
type payCycles struct {
	txs     domain.TransactionRepository
	budgets domain.BudgetRepository
}

// at expects the user's local time.
func (p payCycles) at(ctx context.Context, user domain.User, at time.Time) (payCycle, error) {
	last, next := lastPayday(at, user.Payday), nextPayday(at, user.Payday)
	start, err := p.startOf(ctx, user, at, next)
	if err != nil {
		return payCycle{}, err
	}
	if start.Before(next) {
		return payCycle{start: start, payday: next, next: nextPayday(next, user.Payday)}, nil
	}
	start, err = p.startOf(ctx, user, at, last)
	return payCycle{start: start, payday: last, next: next}, err
}

// startOf is the day the salary of a payday came in, when that was at most a
// week early and is known on the day of at. Otherwise it is the payday itself.
//
// Salary recorded in the middle of the cycle before means the user is paid more
// often than monthly, and then no payment is the early one.
func (p payCycles) startOf(ctx context.Context, user domain.User, at, payday time.Time) (time.Time, error) {
	today, earliest := domain.CalendarDate(at), payday.AddDate(0, 0, -maxDaysOffPayday)
	if today.Before(earliest) {
		return payday, nil
	}
	last := payday.AddDate(0, 0, -1)
	if today.Before(last) {
		last = today
	}
	middle := lastPayday(last, user.Payday).AddDate(0, 0, maxDaysOffPayday+1)
	from, to := datesIn(middle, last, at.Location())
	times, err := p.txs.IncomeTimes(ctx, user.ID, salaryCategory, from, to)
	if err != nil {
		return payday, err
	}
	if len(times) > 0 {
		if first := domain.CalendarDate(times[0].In(at.Location())); !first.Before(earliest) {
			return first, nil
		}
	}
	// The onboarding has the early salary in an opening balance. Its budget
	// starts before the payday and lasts through the whole cycle after it.
	end := nextPayday(payday, user.Payday).AddDate(0, 0, -1)
	budgets, err := p.budgets.ListReserving(ctx, user.ID, today, end)
	if err != nil {
		return payday, err
	}
	for _, b := range budgets {
		start := domain.CalendarDate(b.StartDate)
		if domain.CalendarDate(b.EndDate).Equal(end) && start.Before(payday) && !start.Before(earliest) {
			return start, nil
		}
	}
	return payday, nil
}
