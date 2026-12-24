package application

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

type ReportingService struct {
	accounts     domain.AccountRepository
	budgets      domain.BudgetRepository
	bills        domain.BillRepository
	goals        domain.GoalRepository
	categories   domain.CategoryRepository
	transactions domain.TransactionRepository
	planning     *PlanningService
	clock        ports.Clock
}

func NewReportingService(accounts domain.AccountRepository, budgets domain.BudgetRepository, bills domain.BillRepository, goals domain.GoalRepository, categories domain.CategoryRepository, transactions domain.TransactionRepository, planning *PlanningService, clock ports.Clock) *ReportingService {
	return &ReportingService{accounts: accounts, budgets: budgets, bills: bills, goals: goals, categories: categories, transactions: transactions, planning: planning, clock: clock}
}

func (s *ReportingService) Dashboard(ctx context.Context, user domain.User, at time.Time) (domain.Dashboard, error) {
	if at.IsZero() {
		at = s.clock.Now()
	}
	at, err := inUserTimezone(user, at)
	if err != nil {
		return domain.Dashboard{}, err
	}

	sts, err := s.planning.SafeToSpend(ctx, user, at)
	if err != nil {
		return domain.Dashboard{}, err
	}

	firstDate, lastDate := monthDates(at)
	allocated := map[string]bool{}
	var budgetTotal domain.Money
	active, err := s.budgets.GetActive(ctx, user.ID, at)
	switch {
	case err == nil:
		firstDate, lastDate = active.StartDate, active.EndDate
		amounts := make([]domain.Money, 0, len(active.Allocations))
		for _, alloc := range active.Allocations {
			amounts = append(amounts, alloc.Amount)
			allocated[alloc.CategoryID] = true
		}
		var ok bool
		budgetTotal, ok = addNonNegativeMoney(amounts...)
		if !ok {
			return domain.Dashboard{}, domain.ErrInvalidInput
		}
	case errors.Is(err, domain.ErrNotFound):
		// no active budget: report against the calendar month with nothing allocated
	default:
		return domain.Dashboard{}, err
	}

	start, end := datesIn(firstDate, lastDate, at.Location())
	spent, err := s.transactions.SpentByCategory(ctx, user.ID, start, end)
	if err != nil {
		return domain.Dashboard{}, err
	}
	unbilled, err := s.transactions.UnbilledSpentByCategory(ctx, user.ID, start, end)
	if err != nil {
		return domain.Dashboard{}, err
	}
	var budgetUsed domain.Money
	for categoryID := range allocated {
		budgetUsed += unbilled[categoryID]
	}

	categories, err := s.categories.List(ctx, user.ID, "", true)
	if err != nil {
		return domain.Dashboard{}, err
	}
	names := make(map[string]string, len(categories))
	for _, c := range categories {
		names[c.ID] = c.Name
	}
	topCategories := topSpendCategories(spent, names, 5)

	bills, err := s.bills.List(ctx, user.ID, true)
	if err != nil {
		return domain.Dashboard{}, err
	}

	activeGoals, err := s.goals.List(ctx, user.ID, true)
	if err != nil {
		return domain.Dashboard{}, err
	}
	goalProgress := make([]domain.GoalProgress, 0, len(activeGoals))
	for _, g := range activeGoals {
		contributed, err := s.goals.ContributedTotal(ctx, user.ID, g.ID)
		if err != nil {
			return domain.Dashboard{}, err
		}
		goalProgress = append(goalProgress, domain.GoalProgress{
			GoalID:          g.ID,
			Name:            g.Name,
			TargetAmount:    g.TargetAmount,
			Contributed:     contributed,
			ProgressPercent: int64(proportionalMoney(contributed, 100, int64(g.TargetAmount))),
		})
	}
	sort.Slice(goalProgress, func(i, j int) bool { return goalProgress[i].GoalID < goalProgress[j].GoalID })

	return domain.Dashboard{
		LiquidBalance:          sts.LiquidBalance,
		SafeToSpendToday:       sts.Daily,
		SafeToSpendUntilPayday: sts.UntilPayday,
		DaysUntilPayday:        sts.DaysRemaining - 1,
		AwaitingIncome:         sts.AwaitingIncome,
		BudgetTotal:            budgetTotal,
		BudgetUsed:             budgetUsed,
		BudgetRemaining:        budgetTotal - budgetUsed,
		UpcomingBill:           nextBill(bills, at.Location()),
		Goals:                  goalProgress,
		TopCategories:          topCategories,
	}, nil
}

// CashFlowInput takes Start and End as calendar dates in the user's timezone,
// both included. Each defaults to the edge of the current month.
type CashFlowInput struct {
	Start   time.Time
	End     time.Time
	GroupBy string
}

func (s *ReportingService) CashFlow(ctx context.Context, user domain.User, in CashFlowInput) (domain.CashFlowReport, error) {
	now, err := inUserTimezone(user, s.clock.Now())
	if err != nil {
		return domain.CashFlowReport{}, err
	}

	groupBy := in.GroupBy
	if groupBy == "" {
		groupBy = "day"
	}
	if groupBy != "day" && groupBy != "week" && groupBy != "month" {
		return domain.CashFlowReport{}, domain.ErrInvalidInput
	}

	firstDate, lastDate := monthDates(now)
	if !in.Start.IsZero() {
		firstDate = in.Start
	}
	if !in.End.IsZero() {
		lastDate = in.End
	}
	start, queryEnd := datesIn(firstDate, lastDate, now.Location())
	end := startOfDateIn(lastDate, now.Location())
	if err = domain.ValidateDateRange(start, end); err != nil {
		return domain.CashFlowReport{}, err
	}

	buckets, ok := trendBuckets(firstDate, lastDate, groupBy)
	if !ok {
		return domain.CashFlowReport{}, domain.ErrInvalidInput
	}

	spent, err := s.transactions.SpentByCategory(ctx, user.ID, start, queryEnd)
	if err != nil {
		return domain.CashFlowReport{}, err
	}
	categories, err := s.categories.List(ctx, user.ID, "", true)
	if err != nil {
		return domain.CashFlowReport{}, err
	}
	names := make(map[string]string, len(categories))
	for _, c := range categories {
		names[c.ID] = c.Name
	}
	categoryBreakdown := topSpendCategories(spent, names, len(spent))

	income, expenses, err := s.transactions.CashFlowTotals(ctx, user.ID, start, queryEnd)
	if err != nil {
		return domain.CashFlowReport{}, err
	}

	budgetVsActual := []domain.BudgetVsActualLine{}
	active, err := s.budgets.GetActive(ctx, user.ID, start)
	switch {
	case err == nil:
		unbilled, sumErr := s.transactions.UnbilledSpentByCategory(ctx, user.ID, start, queryEnd)
		if sumErr != nil {
			return domain.CashFlowReport{}, sumErr
		}
		for _, alloc := range active.Allocations {
			actual := unbilled[alloc.CategoryID]
			budgetVsActual = append(budgetVsActual, domain.BudgetVsActualLine{
				CategoryID: alloc.CategoryID,
				Name:       names[alloc.CategoryID],
				Budgeted:   alloc.Amount,
				Actual:     actual,
				Variance:   actual - alloc.Amount,
			})
		}
	case errors.Is(err, domain.ErrNotFound):
		// no active budget: nothing to compare against
	default:
		return domain.CashFlowReport{}, err
	}

	raw, err := s.transactions.CashFlowTrend(ctx, user.ID, start, queryEnd, groupBy)
	if err != nil {
		return domain.CashFlowReport{}, err
	}

	return domain.CashFlowReport{
		Start:             start,
		End:               end,
		GroupBy:           groupBy,
		Income:            income,
		Expenses:          expenses,
		NetCashFlow:       income - expenses,
		CategoryBreakdown: categoryBreakdown,
		BudgetVsActual:    budgetVsActual,
		Trend:             buildTrend(raw, buckets, now.Location()),
	}, nil
}

func (s *ReportingService) Export(ctx context.Context, user domain.User) (domain.Export, error) {
	accounts, err := s.accounts.List(ctx, user.ID, true)
	if err != nil {
		return domain.Export{}, err
	}
	categories, err := s.categories.List(ctx, user.ID, "", true)
	if err != nil {
		return domain.Export{}, err
	}

	transactions := []domain.Transaction{}
	cursor := ""
	for {
		var page []domain.Transaction
		var next string
		page, next, err = s.transactions.List(ctx, user.ID, domain.Page{Cursor: cursor, Limit: 200})
		if err != nil {
			return domain.Export{}, err
		}
		transactions = append(transactions, page...)
		if next == "" {
			break
		}
		cursor = next
	}

	budgets, err := s.budgets.List(ctx, user.ID)
	if err != nil {
		return domain.Export{}, err
	}
	bills, err := s.bills.List(ctx, user.ID, false)
	if err != nil {
		return domain.Export{}, err
	}
	goals, err := s.goals.List(ctx, user.ID, false)
	if err != nil {
		return domain.Export{}, err
	}

	return domain.Export{
		GeneratedAt:  s.clock.Now(),
		Profile:      user,
		Accounts:     accounts,
		Categories:   categories,
		Transactions: transactions,
		Budgets:      budgets,
		Bills:        bills,
		Goals:        goals,
	}, nil
}

// nextBill is the bill with the oldest unpaid due date, which may be overdue.
func nextBill(bills []domain.RecurringBill, location *time.Location) *domain.UpcomingBill {
	var next *domain.UpcomingBill
	for _, bill := range bills {
		due := startOfDateIn(bill.NextUnpaidOccurrence(location), location)
		if next == nil || due.Before(next.DueDate) {
			next = &domain.UpcomingBill{BillID: bill.ID, Name: bill.Name, Amount: bill.Amount, DueDate: due}
		}
	}
	return next
}

func topSpendCategories(spent map[string]domain.Money, names map[string]string, limit int) []domain.CategorySpend {
	out := make([]domain.CategorySpend, 0, len(spent))
	for categoryID, amount := range spent {
		out = append(out, domain.CategorySpend{CategoryID: categoryID, Name: names[categoryID], Amount: amount})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Amount != out[j].Amount {
			return out[i].Amount > out[j].Amount
		}
		return out[i].CategoryID < out[j].CategoryID
	})
	if limit >= 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

func trendBucketStart(t time.Time, groupBy string) time.Time {
	switch groupBy {
	case "week":
		return t.AddDate(0, 0, -(int(t.Weekday())+6)%7)
	case "month":
		return t.AddDate(0, 0, 1-t.Day())
	default:
		return t
	}
}

func nextTrendBucket(t time.Time, groupBy string) time.Time {
	switch groupBy {
	case "week":
		return t.AddDate(0, 0, 7)
	case "month":
		return t.AddDate(0, 1, 0)
	default:
		return t.AddDate(0, 0, 1)
	}
}

// maxTrendPoints allows a leap year by day, or 30 years by month. The dates come
// from the client.
const maxTrendPoints = 366

// trendBuckets lists the start of every bucket from first to last. It reports
// false when there are too many.
func trendBuckets(first, last time.Time, groupBy string) ([]time.Time, bool) {
	last = domain.CalendarDate(last)
	var out []time.Time
	for bucket := trendBucketStart(domain.CalendarDate(first), groupBy); !bucket.After(last); bucket = nextTrendBucket(bucket, groupBy) {
		if len(out) == maxTrendPoints {
			return nil, false
		}
		out = append(out, bucket)
	}
	return out, true
}

// buildTrend fills the gaps. Buckets are matched by calendar date, because the
// instant a date starts is ambiguous where clocks change at midnight.
func buildTrend(raw []domain.TrendPoint, buckets []time.Time, location *time.Location) []domain.CashFlowTrendPoint {
	byBucket := make(map[time.Time]domain.TrendPoint, len(raw))
	for _, p := range raw {
		byBucket[domain.CalendarDate(p.BucketStart.In(location))] = p
	}
	out := make([]domain.CashFlowTrendPoint, 0, len(buckets))
	for _, bucket := range buckets {
		p := byBucket[bucket]
		out = append(out, domain.CashFlowTrendPoint{BucketStart: startOfDateIn(bucket, location), Income: p.Income, Expenses: p.Expenses, Net: p.Income - p.Expenses})
	}
	return out
}
