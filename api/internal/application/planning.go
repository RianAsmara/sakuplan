package application

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

type PlanningService struct {
	accounts domain.AccountRepository
	budgets  domain.BudgetRepository
	bills    domain.BillRepository
	goals    domain.GoalRepository
	clock    ports.Clock
}

func NewPlanningService(accounts domain.AccountRepository, budgets domain.BudgetRepository, bills domain.BillRepository, goals domain.GoalRepository, clock ports.Clock) *PlanningService {
	return &PlanningService{accounts: accounts, budgets: budgets, bills: bills, goals: goals, clock: clock}
}

// SafeToSpend follows docs/FINANCIAL_RULES.md.
//
// The balance is read last. A payment recorded in between then makes the figure
// too low for a moment instead of too high.
func (s *PlanningService) SafeToSpend(ctx context.Context, user domain.User, at time.Time) (domain.SafeToSpend, error) {
	if at.IsZero() {
		at = s.clock.Now()
	}
	at, err := inUserTimezone(user, at)
	if err != nil {
		return domain.SafeToSpend{}, err
	}
	payday := nextPayday(at, user.Payday)
	bills, err := s.bills.List(ctx, user.ID, true)
	if err != nil {
		return domain.SafeToSpend{}, err
	}
	unpaidBills, err := billsTotal(bills, func(b domain.RecurringBill) int { return len(b.UnpaidOccurrences(payday, at.Location())) })
	if err != nil {
		return domain.SafeToSpend{}, err
	}
	first, last := monthDates(at)
	monthStart, monthEnd := datesIn(first, last, at.Location())
	remainingSavings, err := s.goals.RemainingCommitment(ctx, user.ID, monthStart, monthEnd)
	if err != nil {
		return domain.SafeToSpend{}, err
	}
	buffer := user.MinimumBuffer
	budget, err := s.budgets.GetActive(ctx, user.ID, at)
	switch {
	case err == nil:
		buffer = max(buffer, budget.MinimumBuffer)
		start, end := datesIn(budget.StartDate, budget.EndDate, at.Location())
		contributed, sumErr := s.goals.ContributedBetween(ctx, user.ID, start, end)
		if sumErr != nil {
			return domain.SafeToSpend{}, sumErr
		}
		// The goals and the budget describe the same savings, so the larger
		// commitment counts, not both.
		remainingSavings = max(remainingSavings, budget.SavingsCommitment-contributed)
	case !errors.Is(err, domain.ErrNotFound):
		return domain.SafeToSpend{}, err
	}
	liquid, err := s.accounts.LiquidBalance(ctx, user.ID)
	if err != nil {
		return domain.SafeToSpend{}, err
	}
	reserved, ok := addNonNegativeMoney(unpaidBills, remainingSavings, buffer)
	if !ok || liquid < math.MinInt64+reserved {
		return domain.SafeToSpend{}, domain.ErrInvalidInput
	}
	until := liquid - reserved
	days := daysBetween(at, payday) + 1
	daily := until / domain.Money(days)
	risk := "healthy"
	if until < 0 {
		risk = "high"
	} else if daily == 0 {
		risk = "attention"
	}
	return domain.SafeToSpend{LiquidBalance: liquid, UpcomingBills: unpaidBills, RemainingSavingsCommitment: remainingSavings, MinimumBuffer: buffer, UntilPayday: until, Daily: daily, DaysRemaining: days, RiskLevel: risk}, nil
}

// billsTotal adds each bill's amount as many times as it has occurrences.
func billsTotal(bills []domain.RecurringBill, occurrences func(domain.RecurringBill) int) (domain.Money, error) {
	var total domain.Money
	for _, bill := range bills {
		for range occurrences(bill) {
			sum, ok := addNonNegativeMoney(total, bill.Amount)
			if !ok {
				return 0, domain.ErrInvalidInput
			}
			total = sum
		}
	}
	return total, nil
}

// nextPayday is the first payday, as a calendar date, strictly after the day at
// falls on.
func nextPayday(at time.Time, day int) time.Time {
	if day < 1 || day > 31 {
		day = 25
	}
	payday := domain.DateWithClampedDay(at.Year(), at.Month(), day)
	if !payday.After(domain.CalendarDate(at)) {
		payday = domain.DateWithClampedDay(at.Year(), at.Month()+1, day)
	}
	return payday
}
