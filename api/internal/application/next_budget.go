package application

import (
	"context"
	"time"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

// NextBudgetService proposes a budget for the present payday cycle. It stores
// nothing: the user changes and confirms the proposal.
type NextBudgetService struct {
	budgets    domain.BudgetRepository
	categories domain.CategoryRepository
	bills      domain.BillRepository
	goals      domain.GoalRepository
	cycles     payCycles
	clock      ports.Clock
}

func NewNextBudgetService(budgets domain.BudgetRepository, categories domain.CategoryRepository, bills domain.BillRepository, goals domain.GoalRepository, txs domain.TransactionRepository, clock ports.Clock) *NextBudgetService {
	return &NextBudgetService{budgets: budgets, categories: categories, bills: bills, goals: goals, cycles: payCycles{txs, budgets}, clock: clock}
}

// ProposedGoal is what one goal asks for in the cycle.
type ProposedGoal struct {
	Name       string       `json:"name"`
	Amount     domain.Money `json:"amount"`
	TargetDate string       `json:"target_date"`
}

type NextBudget struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	// PreviousEnd is empty when there is no earlier budget to copy.
	PreviousEnd       string                  `json:"previous_end"`
	ExpectedIncome    domain.Money            `json:"expected_income"`
	FixedBills        domain.Money            `json:"fixed_bills"`
	SavingsCommitment domain.Money            `json:"savings_commitment"`
	MinimumBuffer     domain.Money            `json:"minimum_buffer"`
	Allocations       map[string]domain.Money `json:"allocations"`
	Goals             []ProposedGoal          `json:"goals"`
}

// Propose copies income, buffer and allocations of the last budget and
// calculates bills and goals again. It returns ErrConflict while a budget
// covers today.
func (s *NextBudgetService) Propose(ctx context.Context, user domain.User) (NextBudget, error) {
	now, err := inUserTimezone(user, s.clock.Now())
	if err != nil {
		return NextBudget{}, err
	}
	budgets, err := s.budgets.List(ctx, user.ID)
	if err != nil {
		return NextBudget{}, err
	}
	today := domain.CalendarDate(now)
	cycle, err := s.cycles.at(ctx, user, now)
	if err != nil {
		return NextBudget{}, err
	}
	start, end := cycle.start, cycle.next.AddDate(0, 0, -1)
	var previous *domain.BudgetPeriod
	for i, b := range budgets {
		first, last := domain.CalendarDate(b.StartDate), domain.CalendarDate(b.EndDate)
		switch {
		case b.Status != domain.BudgetActive:
		case last.Before(today):
			start = laterOf(start, last.AddDate(0, 0, 1))
			if previous == nil || last.After(domain.CalendarDate(previous.EndDate)) {
				previous = &budgets[i]
			}
		case first.After(today):
			if !first.After(end) {
				end = first.AddDate(0, 0, -1)
			}
		default:
			return NextBudget{}, domain.ErrConflict
		}
	}

	out := NextBudget{StartDate: start.Format(time.DateOnly), EndDate: end.Format(time.DateOnly), MinimumBuffer: user.MinimumBuffer, Allocations: map[string]domain.Money{}, Goals: []ProposedGoal{}}
	bills, err := s.bills.List(ctx, user.ID, false)
	if err != nil {
		return NextBudget{}, err
	}
	if out.FixedBills, err = billsDue(bills, start, end, now.Location()); err != nil {
		return NextBudget{}, err
	}
	hasGoals, err := s.addGoals(ctx, user, &out, cycle, end, now.Location())
	if err != nil || previous == nil {
		return out, err
	}

	out.PreviousEnd = domain.CalendarDate(previous.EndDate).Format(time.DateOnly)
	out.ExpectedIncome = previous.ExpectedIncome
	out.MinimumBuffer = max(user.MinimumBuffer, previous.MinimumBuffer)
	if !hasGoals {
		out.SavingsCommitment = previous.SavingsCommitment
	}
	categories, err := s.categories.List(ctx, user.ID, domain.CategoryExpense, false)
	if err != nil {
		return NextBudget{}, err
	}
	usable := make(map[string]bool, len(categories))
	for _, c := range categories {
		usable[c.ID] = c.ArchivedAt == nil
	}
	for _, a := range previous.Allocations {
		if usable[a.CategoryID] {
			out.Allocations[a.CategoryID] = a.Amount
		}
	}
	return out, nil
}

// addGoals adds what every active goal asks for: its commitment, or more when a
// date would otherwise be missed, and never more than is missing. It reports
// whether the user has goals at all.
func (s *NextBudgetService) addGoals(ctx context.Context, user domain.User, out *NextBudget, cycle payCycle, end time.Time, location *time.Location) (bool, error) {
	goals, err := s.goals.List(ctx, user.ID, false)
	if err != nil {
		return false, err
	}
	thisCycle, err := s.goals.SpendableByGoal(ctx, user.ID, startOfDateIn(cycle.start, location))
	if err != nil {
		return false, err
	}
	for _, g := range goals {
		if g.Status != domain.GoalActive || domain.CalendarDate(g.CommitmentStartsOn).After(end) {
			continue
		}
		contributed, sumErr := s.goals.ContributedTotal(ctx, user.ID, g.ID)
		if sumErr != nil {
			return false, sumErr
		}
		// What was missing when the cycle began: the budget itself subtracts
		// the contributions since.
		missing := g.TargetAmount - contributed + thisCycle[g.ID]
		amount, date := min(g.MonthlyCommitment, missing), ""
		if !g.TargetDate.IsZero() {
			target := domain.CalendarDate(g.TargetDate)
			date = target.Format(time.DateOnly)
			if !target.Before(cycle.start) && missing > 0 {
				amount = max(amount, ceilDiv(missing, domain.Money(paydaysUntil(cycle.payday, target, user.Payday))))
			}
		}
		if amount <= 0 {
			continue
		}
		out.Goals = append(out.Goals, ProposedGoal{Name: g.Name, Amount: amount, TargetDate: date})
		total, ok := addNonNegativeMoney(out.SavingsCommitment, amount)
		if !ok {
			return false, domain.ErrInvalidInput
		}
		out.SavingsCommitment = total
	}
	return len(goals) > 0, nil
}
