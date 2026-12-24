package application

import (
	"context"
	"time"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

// maxBudgetDays is a leap year. The dates come from the client, and adding up the
// bills of a period takes longer the longer it is.
const maxBudgetDays = 366

type BudgetService struct {
	repo       domain.BudgetRepository
	categories domain.CategoryRepository
	bills      domain.BillRepository
	audits     domain.AuditRepository
	uow        ports.UnitOfWork
	clock      ports.Clock
	ids        ports.IDGenerator
}

func NewBudgetService(repo domain.BudgetRepository, categories domain.CategoryRepository, bills domain.BillRepository, audits domain.AuditRepository, uow ports.UnitOfWork, clock ports.Clock, ids ports.IDGenerator) *BudgetService {
	return &BudgetService{repo: repo, categories: categories, bills: bills, audits: audits, uow: uow, clock: clock, ids: ids}
}

type CreateBudgetInput struct {
	StartDate, EndDate                               time.Time
	ExpectedIncome, SavingsCommitment, MinimumBuffer domain.Money
	Source                                           domain.BudgetSource
	Allocations                                      map[string]domain.Money
	// Timezone is the user's. The dates arrive as instants, and local midnight
	// is still the day before in UTC. When empty, their own location is used.
	Timezone string
}

// CreateDraft accepts a draft that plans more than the expected income.
func (s *BudgetService) CreateDraft(ctx context.Context, userID string, in CreateBudgetInput) (domain.BudgetPeriod, error) {
	if in.Timezone != "" {
		location, err := time.LoadLocation(in.Timezone)
		if err != nil {
			return domain.BudgetPeriod{}, domain.ErrInvalidInput
		}
		in.StartDate, in.EndDate = calendarDateIn(in.StartDate, location), calendarDateIn(in.EndDate, location)
	}
	if err := domain.ValidateDateRange(in.StartDate, in.EndDate); err != nil {
		return domain.BudgetPeriod{}, err
	}
	if budgetTooLong(in.StartDate, in.EndDate) {
		return domain.BudgetPeriod{}, domain.ErrInvalidInput
	}
	if in.ExpectedIncome < 0 || in.SavingsCommitment < 0 || in.MinimumBuffer < 0 {
		return domain.BudgetPeriod{}, domain.ErrInvalidInput
	}
	if in.Source == "" {
		in.Source = domain.BudgetManual
	}
	now := s.clock.Now()
	b := domain.BudgetPeriod{ID: s.ids.New(), UserID: userID, StartDate: in.StartDate, EndDate: in.EndDate, ExpectedIncome: in.ExpectedIncome, SavingsCommitment: in.SavingsCommitment, MinimumBuffer: in.MinimumBuffer, Status: domain.BudgetDraft, Source: in.Source, CreatedAt: now, UpdatedAt: now}
	for categoryID, amount := range in.Allocations {
		if amount < 0 || categoryID == "" {
			return domain.BudgetPeriod{}, domain.ErrInvalidInput
		}
		category, err := s.categories.Get(ctx, userID, categoryID)
		if err != nil {
			return domain.BudgetPeriod{}, err
		}
		if category.Kind != domain.CategoryExpense || category.ArchivedAt != nil {
			return domain.BudgetPeriod{}, domain.ErrInvalidInput
		}
		b.Allocations = append(b.Allocations, domain.BudgetAllocation{ID: s.ids.New(), BudgetPeriodID: b.ID, CategoryID: categoryID, Amount: amount})
	}
	// Spending more than the income is a warning at activation, not an error here.
	if _, ok := plannedTotal(b); !ok {
		return domain.BudgetPeriod{}, domain.ErrInvalidInput
	}
	return s.repo.Create(ctx, b)
}

// Activate makes a draft the active budget. When its obligations exceed the
// expected income it returns a domain.BudgetShortfallError, unless the user has
// acknowledged the shortfall; the override is then audited (BUD-004).
func (s *BudgetService) Activate(ctx context.Context, user domain.User, budgetID string, acknowledgeShortfall bool) (domain.BudgetPeriod, error) {
	now, zoneErr := inUserTimezone(user, s.clock.Now())
	if zoneErr != nil {
		return domain.BudgetPeriod{}, zoneErr
	}
	var out domain.BudgetPeriod
	err := s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		b, err := s.repo.GetForUpdate(txctx, user.ID, budgetID)
		if err != nil {
			return err
		}
		if b.Status != domain.BudgetDraft {
			return domain.ErrConflict
		}
		if budgetTooLong(b.StartDate, b.EndDate) { // a draft from before the limit
			return domain.ErrInvalidInput
		}
		for _, allocation := range b.Allocations {
			category, categoryErr := s.categories.Get(txctx, user.ID, allocation.CategoryID)
			if categoryErr != nil {
				return categoryErr
			}
			if category.Kind != domain.CategoryExpense || category.ArchivedAt != nil {
				return domain.ErrInvalidInput
			}
		}
		bills, err := s.bills.List(txctx, user.ID, false)
		if err != nil {
			return err
		}
		shortfall, err := budgetShortfall(b, bills, now.Location())
		if err != nil {
			return err
		}
		if shortfall.Shortfall > 0 && !acknowledgeShortfall {
			return shortfall
		}
		if out, err = s.repo.Activate(txctx, user.ID, budgetID, now); err != nil || shortfall.Shortfall <= 0 {
			return err
		}
		return s.audits.Append(txctx, domain.AuditEvent{ID: s.ids.New(), ActorType: "user", ActorID: user.ID, Action: "budget.shortfall_acknowledged", TargetType: "budget", TargetID: b.ID, OccurredAt: now})
	})
	if err != nil {
		return domain.BudgetPeriod{}, err
	}
	return out, nil
}

func budgetTooLong(start, end time.Time) bool { return daysBetween(start, end) >= maxBudgetDays }

// budgetShortfall compares a budget's obligations with its expected income.
// Bills count once per due date in the period, whether or not they are paid.
func budgetShortfall(b domain.BudgetPeriod, bills []domain.RecurringBill, location *time.Location) (domain.BudgetShortfallError, error) {
	fixedBills, err := billsDue(bills, b.StartDate, b.EndDate, location)
	if err != nil {
		return domain.BudgetShortfallError{}, err
	}
	planned, ok := plannedTotal(b)
	if !ok {
		return domain.BudgetShortfallError{}, domain.ErrInvalidInput
	}
	obligations, ok := addNonNegativeMoney(planned, fixedBills)
	if !ok {
		return domain.BudgetShortfallError{}, domain.ErrInvalidInput
	}
	return domain.BudgetShortfallError{
		ExpectedIncome: b.ExpectedIncome, FixedBills: fixedBills, SavingsCommitment: b.SavingsCommitment, MinimumBuffer: b.MinimumBuffer,
		Allocations: planned - b.SavingsCommitment - b.MinimumBuffer, Shortfall: obligations - b.ExpectedIncome,
	}, nil
}

// billsDue totals the bills due from first to last, both included. Stopped
// bills count for the due dates already paid.
func billsDue(bills []domain.RecurringBill, first, last time.Time, location *time.Location) (domain.Money, error) {
	return billsTotal(bills, func(b domain.RecurringBill) int { return len(b.CommittedDates(first, last, location)) })
}

// SetAllocation sets one category's allocation on a draft or active budget,
// adding it when absent. Raising it past the expected income is rejected;
// lowering always works, also on a budget that is already over. It joins the caller's unit of work when there is one.
func (s *BudgetService) SetAllocation(ctx context.Context, userID, budgetID, categoryID string, amount domain.Money) (domain.BudgetPeriod, error) {
	if budgetID == "" || categoryID == "" || amount < 0 {
		return domain.BudgetPeriod{}, domain.ErrInvalidInput
	}
	var out domain.BudgetPeriod
	err := s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		b, err := s.repo.GetForUpdate(txctx, userID, budgetID)
		if err != nil {
			return err
		}
		if b.Status == domain.BudgetClosed {
			return domain.ErrConflict
		}
		category, err := s.categories.Get(txctx, userID, categoryID)
		if err != nil {
			return err
		}
		if category.Kind != domain.CategoryExpense || category.ArchivedAt != nil {
			return domain.ErrInvalidInput
		}
		var current domain.Money
		allocation := domain.BudgetAllocation{ID: s.ids.New(), BudgetPeriodID: b.ID, CategoryID: category.ID, Amount: amount}
		proposed := b
		proposed.Allocations = []domain.BudgetAllocation{allocation}
		for _, existing := range b.Allocations {
			if existing.CategoryID == category.ID {
				current = existing.Amount
			} else {
				proposed.Allocations = append(proposed.Allocations, existing)
			}
		}
		total, ok := plannedTotal(proposed)
		if !ok {
			return domain.ErrInvalidInput
		}
		if amount > current && total > b.ExpectedIncome {
			return domain.ErrBudgetOverallocated
		}
		now := s.clock.Now()
		if out, err = s.repo.SetAllocation(txctx, userID, allocation, now); err != nil {
			return err
		}
		return s.audits.Append(txctx, domain.AuditEvent{ID: s.ids.New(), ActorType: "user", ActorID: userID, Action: "budget.allocation_set", TargetType: "budget", TargetID: b.ID, Metadata: map[string]string{"category_id": category.ID}, OccurredAt: now})
	})
	if err != nil {
		return domain.BudgetPeriod{}, err
	}
	return out, nil
}

// Active returns the active budget for today in the user's timezone.
func (s *BudgetService) Active(ctx context.Context, user domain.User) (domain.BudgetPeriod, error) {
	today, err := inUserTimezone(user, s.clock.Now())
	if err != nil {
		return domain.BudgetPeriod{}, err
	}
	return s.repo.GetActive(ctx, user.ID, today)
}

// plannedTotal is savings, buffer and allocations together. Bills are not part
// of it. It reports false for a negative value or an overflow.
func plannedTotal(b domain.BudgetPeriod) (domain.Money, bool) {
	values := make([]domain.Money, 0, len(b.Allocations)+2)
	values = append(values, b.SavingsCommitment, b.MinimumBuffer)
	for _, allocation := range b.Allocations {
		values = append(values, allocation.Amount)
	}
	return addNonNegativeMoney(values...)
}
