package application

import (
	"context"
	"errors"
	"math"
	"sort"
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

type RecommendationService struct{}

func NewRecommendationService() *RecommendationService { return &RecommendationService{} }
func (s *RecommendationService) Generate(in domain.RecommendationInput) (domain.Recommendation, error) {
	if in.ExpectedIncome <= 0 || in.FixedBills < 0 || in.DebtPayments < 0 || in.RequestedSavings < 0 || in.MinimumBuffer < 0 || in.Dependants < 0 {
		return domain.Recommendation{}, domain.ErrInvalidInput
	}
	mandatory, ok := addNonNegativeMoney(in.FixedBills, in.DebtPayments, in.MinimumBuffer)
	if !ok {
		return domain.Recommendation{}, domain.ErrInvalidInput
	}
	available := in.ExpectedIncome - mandatory
	if available < 0 {
		return domain.Recommendation{Mode: in.Mode, MinimumBuffer: in.MinimumBuffer, Unallocated: available, Warnings: []string{"MANDATORY_OBLIGATIONS_EXCEED_INCOME"}, ReasonCodes: []string{"PROTECT_MANDATORY_OBLIGATIONS"}}, nil
	}
	savingsRate := int64(20)
	switch in.Mode {
	case domain.RecommendationConservative:
		savingsRate = 30
	case domain.RecommendationFlexible:
		savingsRate = 10
	case domain.RecommendationBalanced, "":
		in.Mode = domain.RecommendationBalanced
	default:
		return domain.Recommendation{}, domain.ErrInvalidInput
	}
	savings := proportionalMoney(available, savingsRate, 100)
	if in.RequestedSavings > savings {
		savings = in.RequestedSavings
	}
	if savings > available {
		savings = available
	}
	spendable := available - savings
	allocs := map[string]domain.Money{}
	lockedTotal := domain.Money(0)
	for key, value := range in.LockedAllocations {
		if key == "" || value < 0 {
			return domain.Recommendation{}, domain.ErrInvalidInput
		}
		next, valid := addNonNegativeMoney(lockedTotal, value)
		if !valid {
			return domain.Recommendation{}, domain.ErrInvalidInput
		}
		allocs[key] = value
		lockedTotal = next
	}
	if lockedTotal > spendable {
		return domain.Recommendation{}, domain.ErrBudgetOverallocated
	}
	remaining := spendable - lockedTotal
	weights := in.CategoryWeights
	if len(weights) == 0 {
		weights = map[string]int{"food": 40, "transport": 20, "household": 20, "health": 10, "lifestyle": 10}
	}
	unlockedKeys := make([]string, 0, len(weights))
	var totalWeight int64
	for key, weight := range weights {
		if key == "" || weight < 0 || weight > 10_000 {
			return domain.Recommendation{}, domain.ErrInvalidInput
		}
		if weight == 0 {
			continue
		}
		if _, locked := allocs[key]; locked {
			continue
		}
		if totalWeight > 1_000_000-int64(weight) {
			return domain.Recommendation{}, domain.ErrInvalidInput
		}
		unlockedKeys = append(unlockedKeys, key)
		totalWeight += int64(weight)
	}
	sort.Strings(unlockedKeys)
	allocated := domain.Money(0)
	for i, k := range unlockedKeys {
		amount := domain.Money(0)
		if totalWeight > 0 {
			amount = proportionalMoney(remaining, int64(weights[k]), totalWeight)
		}
		if i == len(unlockedKeys)-1 {
			amount = remaining - allocated
		}
		allocs[k] = amount
		allocated += amount
	}
	return domain.Recommendation{Mode: in.Mode, SavingsCommitment: savings, MinimumBuffer: in.MinimumBuffer, Allocations: allocs, Unallocated: spendable - lockedTotal - allocated, ReasonCodes: []string{"MODE_BASED_SAVINGS_RATE", "PROTECT_FIXED_BILLS", "PROTECT_MINIMUM_BUFFER"}}, nil
}
