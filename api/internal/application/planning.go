package application

import (
	"context"
	"math"
	"slices"
	"time"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

type PlanningService struct {
	accounts domain.AccountRepository
	budgets  domain.BudgetRepository
	bills    domain.BillRepository
	goals    domain.GoalRepository
	txs      domain.TransactionRepository
	clock    ports.Clock
}

func NewPlanningService(accounts domain.AccountRepository, budgets domain.BudgetRepository, bills domain.BillRepository, goals domain.GoalRepository, txs domain.TransactionRepository, clock ports.Clock) *PlanningService {
	return &PlanningService{accounts: accounts, budgets: budgets, bills: bills, goals: goals, txs: txs, clock: clock}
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
	cycle, err := payCycles{s.txs, s.budgets}.at(ctx, user, at)
	if err != nil {
		return domain.SafeToSpend{}, err
	}
	payday := cycle.next
	bills, err := s.bills.List(ctx, user.ID, true)
	if err != nil {
		return domain.SafeToSpend{}, err
	}
	unpaidBills, err := billsTotal(bills, func(b domain.RecurringBill) int { return len(b.UnpaidOccurrences(payday, at.Location())) })
	if err != nil {
		return domain.SafeToSpend{}, err
	}
	since := cycle.start
	// With an early salary the cycle of the coming payday counts already, so
	// what begins on that payday does too.
	counted := laterOf(domain.CalendarDate(at), cycle.payday)
	remainingSavings, err := s.goalCommitments(ctx, user.ID, at, counted, since)
	if err != nil {
		return domain.SafeToSpend{}, err
	}
	buffer := user.MinimumBuffer
	budgets, err := s.budgets.ListReserving(ctx, user.ID, counted, since)
	if err != nil {
		return domain.SafeToSpend{}, err
	}
	// The goals and the budgets describe the same savings, so the largest
	// commitment counts, not all of them.
	for _, budget := range budgets {
		from := domain.CalendarDate(budget.StartDate)
		if from.Equal(cycle.payday) {
			from = since
		}
		contributed, sumErr := s.goals.SpendableByGoal(ctx, user.ID, startOfDateIn(from, at.Location()))
		if sumErr != nil {
			return domain.SafeToSpend{}, sumErr
		}
		unmet := budget.SavingsCommitment
		for _, amount := range contributed {
			unmet -= amount
		}
		remainingSavings = max(remainingSavings, unmet)
		buffer = max(buffer, budget.MinimumBuffer)
	}
	released := user.BufferReleasedOn != nil && !domain.CalendarDate(*user.BufferReleasedOn).Before(since)
	if released {
		buffer = 0
	}
	awaiting, err := s.awaitingIncome(ctx, user, at, cycle)
	if err != nil {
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
	return domain.SafeToSpend{LiquidBalance: liquid, UpcomingBills: unpaidBills, RemainingSavingsCommitment: remainingSavings, MinimumBuffer: buffer, UntilPayday: until, Daily: daily, DaysRemaining: days, RiskLevel: risk, BufferReleased: released, AwaitingIncome: awaiting}, nil
}

// goalCommitments sums what active goals still ask for in the cycle that began
// on since. Goals that start after counted do not ask yet. A goal never needs more than what is missing from its
// target.
func (s *PlanningService) goalCommitments(ctx context.Context, userID string, at, counted, since time.Time) (domain.Money, error) {
	goals, err := s.goals.List(ctx, userID, true)
	if err != nil {
		return 0, err
	}
	thisCycle, err := s.goals.SpendableByGoal(ctx, userID, startOfDateIn(since, at.Location()))
	if err != nil {
		return 0, err
	}
	var total domain.Money
	for _, goal := range goals {
		if counted.Before(domain.CalendarDate(goal.CommitmentStartsOn)) {
			continue
		}
		contributed, err := s.goals.ContributedTotal(ctx, userID, goal.ID)
		if err != nil {
			return 0, err
		}
		need := min(goal.MonthlyCommitment-thisCycle[goal.ID], goal.TargetAmount-contributed)
		sum, ok := addNonNegativeMoney(total, max(need, 0))
		if !ok {
			return 0, domain.ErrInvalidInput
		}
		total = sum
	}
	return total, nil
}

// earlySalaryDays is how long before payday any income, whatever its category,
// still answers the question for that salary.
const earlySalaryDays = 3

// awaitingIncome tells whether to ask for the salary of the last payday: no
// income is recorded for it, and it is not in the opening balance of the user's
// first account. It changes no figure.
func (s *PlanningService) awaitingIncome(ctx context.Context, user domain.User, at time.Time, cycle payCycle) (bool, error) {
	if cycle.early() {
		return false, nil
	}
	payday := cycle.payday
	accounts, err := s.accounts.List(ctx, user.ID, true)
	if err != nil {
		return false, err
	}
	if !slices.ContainsFunc(accounts, func(a domain.FinancialAccount) bool {
		return domain.CalendarDate(a.CreatedAt.In(at.Location())).Before(payday)
	}) {
		return false, nil
	}
	start, end := datesIn(payday.AddDate(0, 0, -earlySalaryDays), cycle.next, at.Location())
	income, _, err := s.txs.CashFlowTotals(ctx, user.ID, start, end)
	return income == 0, err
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
	payday := paydayIn(at.Year(), at.Month(), day)
	if !payday.After(domain.CalendarDate(at)) {
		payday = paydayIn(at.Year(), at.Month()+1, day)
	}
	return payday
}

// lastPayday is the latest payday up to and including the day at falls on.
func lastPayday(at time.Time, day int) time.Time {
	payday := paydayIn(at.Year(), at.Month(), day)
	if payday.After(domain.CalendarDate(at)) {
		payday = paydayIn(at.Year(), at.Month()-1, day)
	}
	return payday
}

func paydayIn(year int, month time.Month, day int) time.Time {
	if day < 1 || day > 31 {
		day = 25
	}
	return domain.DateWithClampedDay(year, month, day)
}
