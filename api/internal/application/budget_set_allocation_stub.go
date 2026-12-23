package application

import (
	"context"

	"github.com/sakuplan/api/internal/domain"
)

// SetAllocation is a placeholder so this branch compiles.
//
// DELETE THIS FILE AT MERGE: the allocation-edit branch (BUD-003, BUD-004)
// provides the real method. This one takes no lock, writes no audit event, and
// the PostgreSQL repository still rejects active budgets with ErrConflict.
func (s *BudgetService) SetAllocation(ctx context.Context, userID, budgetID, categoryID string, amount domain.Money) (domain.BudgetPeriod, error) {
	budget, err := s.repo.Get(ctx, userID, budgetID)
	if err != nil {
		return domain.BudgetPeriod{}, err
	}
	allocations := []domain.BudgetAllocation{{ID: s.ids.New(), BudgetPeriodID: budgetID, CategoryID: categoryID, Amount: amount}}
	for _, allocation := range budget.Allocations {
		if allocation.CategoryID != categoryID {
			allocations = append(allocations, allocation)
		}
	}
	budget.Allocations = allocations
	if err := validateBudget(budget); err != nil {
		return domain.BudgetPeriod{}, err
	}
	return s.repo.ReplaceAllocations(ctx, userID, budgetID, allocations, s.clock.Now())
}
