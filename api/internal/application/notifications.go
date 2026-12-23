package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

const (
	maxNotificationPage = 100
	scanPageSize        = 200
)

type NotificationService struct {
	repo         domain.NotificationRepository
	users        domain.UserRepository
	budgets      domain.BudgetRepository
	bills        domain.BillRepository
	goals        domain.GoalRepository
	categories   domain.CategoryRepository
	transactions domain.TransactionRepository
	planning     *PlanningService
	clock        ports.Clock
	ids          ports.IDGenerator
}

func NewNotificationService(repo domain.NotificationRepository, users domain.UserRepository, budgets domain.BudgetRepository, bills domain.BillRepository, goals domain.GoalRepository, categories domain.CategoryRepository, transactions domain.TransactionRepository, planning *PlanningService, clock ports.Clock, ids ports.IDGenerator) *NotificationService {
	return &NotificationService{repo: repo, users: users, budgets: budgets, bills: bills, goals: goals, categories: categories, transactions: transactions, planning: planning, clock: clock, ids: ids}
}

type NotificationInbox struct {
	Items       []domain.Notification
	NextCursor  string
	UnreadCount int64
}

func (s *NotificationService) List(ctx context.Context, userID string, page domain.Page) (NotificationInbox, error) {
	page = page.Normalized()
	if page.Limit > maxNotificationPage {
		page.Limit = maxNotificationPage
	}
	items, next, err := s.repo.List(ctx, userID, page)
	if err != nil {
		return NotificationInbox{}, err
	}
	unread, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return NotificationInbox{}, err
	}
	return NotificationInbox{Items: items, NextCursor: next, UnreadCount: unread}, nil
}

func (s *NotificationService) MarkRead(ctx context.Context, userID, id string) (domain.Notification, error) {
	return s.repo.MarkRead(ctx, userID, id, s.clock.Now())
}

func (s *NotificationService) Preferences(ctx context.Context, userID string) (domain.NotificationPreferences, error) {
	prefs, err := s.repo.Preferences(ctx, userID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.DefaultNotificationPreferences(), nil
	}
	return prefs, err
}

func (s *NotificationService) UpdatePreferences(ctx context.Context, userID string, prefs domain.NotificationPreferences) (domain.NotificationPreferences, error) {
	if err := s.repo.SavePreferences(ctx, userID, prefs, s.clock.Now()); err != nil {
		return domain.NotificationPreferences{}, err
	}
	return prefs, nil
}

// ScanAll scans every active user. One user's failure does not stop the
// others; all failures are returned joined.
func (s *NotificationService) ScanAll(ctx context.Context, at time.Time) error {
	var failures []error
	after := ""
	for {
		ids, err := s.repo.ActiveUserIDs(ctx, after, scanPageSize)
		if err != nil {
			return errors.Join(append(failures, fmt.Errorf("list active users: %w", err))...)
		}
		for _, id := range ids {
			if err := ctx.Err(); err != nil {
				return errors.Join(append(failures, err)...)
			}
			if err := s.ScanUser(ctx, id, at); err != nil {
				failures = append(failures, fmt.Errorf("scan user %s: %w", id, err))
			}
		}
		if len(ids) < scanPageSize {
			return errors.Join(failures...)
		}
		after = ids[len(ids)-1]
	}
}

// userScan is the state shared by the rules of one scan. now is in the user's
// timezone; today is its calendar date.
type userScan struct {
	user  domain.User
	now   time.Time
	today time.Time
}

// ScanUser creates the notifications due for one user at the given time.
// Running it again is safe: every occurrence has a stable dedupe key.
// Users who are no longer active are skipped.
func (s *NotificationService) ScanUser(ctx context.Context, userID string, at time.Time) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Status != domain.UserStatusActive {
		return nil
	}
	now, err := inUserTimezone(user, at)
	if err != nil {
		return err
	}
	prefs, err := s.Preferences(ctx, userID)
	if err != nil {
		return err
	}
	scan := userScan{user: user, now: now, today: calendarDate(now)}
	rules := []struct {
		enabled bool
		run     func(context.Context, userScan) error
	}{
		{prefs.BillReminder, s.scanBills},
		{prefs.Budget80 || prefs.BudgetExceeded, func(ctx context.Context, scan userScan) error { return s.scanBudget(ctx, scan, prefs) }},
		{prefs.DailySpending, s.scanDailySpending},
		{prefs.GoalBehind, s.scanGoals},
		{prefs.WeeklySummary, s.scanWeek},
	}
	var failures []error
	for _, rule := range rules {
		if rule.enabled {
			failures = append(failures, rule.run(ctx, scan))
		}
	}
	return errors.Join(failures...)
}

func (s *NotificationService) notify(ctx context.Context, scan userScan, kind domain.NotificationType, occurrence, message string) error {
	return s.repo.Add(ctx, domain.Notification{
		ID: s.ids.New(), UserID: scan.user.ID, Type: kind, Message: message,
		DedupeKey: string(kind) + ":" + occurrence, CreatedAt: scan.now.UTC(),
	})
}

func (s *NotificationService) scanBills(ctx context.Context, scan userScan) error {
	bills, err := s.bills.List(ctx, scan.user.ID, true)
	if err != nil {
		return err
	}
	for _, bill := range bills {
		for _, due := range unpaidDueDates(bill, scan.today, scan.today.AddDate(0, 0, bill.ReminderDays)) {
			message := fmt.Sprintf("Tagihan %s sebesar %s jatuh tempo pada %s.", bill.Name, formatRupiah(bill.Amount), formatIndonesianDate(due))
			if err := s.notify(ctx, scan, domain.NotificationBillReminder, bill.ID+":"+due.Format(time.DateOnly), message); err != nil {
				return err
			}
		}
	}
	return nil
}

// unpaidDueDates lists a monthly bill's due dates from first to last inclusive
// (calendar dates) that are after its last paid due date. Bills can only be
// created as monthly, so other frequencies have no schedule here.
func unpaidDueDates(bill domain.RecurringBill, first, last time.Time) []time.Time {
	if bill.Frequency != domain.BillMonthly {
		return nil
	}
	var out []time.Time
	for month := time.Date(first.Year(), first.Month(), 1, 0, 0, 0, 0, time.UTC); !month.After(last); month = month.AddDate(0, 1, 0) {
		due := dateWithClampedDay(month.Year(), month.Month(), bill.DueDay, time.UTC)
		paid := bill.LastPaidDueDate != nil && !due.After(calendarDate(*bill.LastPaidDueDate))
		if !paid && !due.Before(first) && !due.After(last) {
			out = append(out, due)
		}
	}
	return out
}

func (s *NotificationService) scanBudget(ctx context.Context, scan userScan, prefs domain.NotificationPreferences) error {
	budget, err := s.budgets.GetActive(ctx, scan.user.ID, scan.today)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	location := scan.now.Location()
	spent, err := s.transactions.SpentByCategory(ctx, scan.user.ID, startOfDateIn(budget.StartDate, location), startOfDateIn(budget.EndDate.AddDate(0, 0, 1), location))
	if err != nil {
		return err
	}
	names, err := s.categoryNames(ctx, scan.user.ID)
	if err != nil {
		return err
	}
	for _, allocation := range budget.Allocations {
		used, limit := spent[allocation.CategoryID], allocation.Amount
		occurrence := budget.ID + ":" + allocation.CategoryID
		var kind domain.NotificationType
		var message string
		switch {
		case used > limit && prefs.BudgetExceeded:
			kind = domain.NotificationBudgetExceeded
			message = fmt.Sprintf("Pengeluaran %s sebesar %s sudah melebihi alokasi %s.", names[allocation.CategoryID], formatRupiah(used), formatRupiah(limit))
		// used >= 80% of limit, written as remaining <= 20% to avoid overflow.
		case limit > 0 && used <= limit && limit-used <= limit/5 && prefs.Budget80:
			kind = domain.NotificationBudget80
			message = fmt.Sprintf("Pengeluaran %s sudah mencapai %s dari alokasi %s.", names[allocation.CategoryID], formatRupiah(used), formatRupiah(limit))
		default:
			continue
		}
		if err := s.notify(ctx, scan, kind, occurrence, message); err != nil {
			return err
		}
	}
	return nil
}

func (s *NotificationService) categoryNames(ctx context.Context, userID string) (map[string]string, error) {
	categories, err := s.categories.List(ctx, userID, domain.CategoryExpense, true)
	if err != nil {
		return nil, err
	}
	names := make(map[string]string, len(categories))
	for _, category := range categories {
		names[category.ID] = category.Name
	}
	return names, nil
}

// scanDailySpending compares today's expenses with the daily safe amount as it
// stood before them.
//
// SafeToSpend works from the current balance, which today's expenses already
// lowered, so its Daily shrinks as the user spends. The rule undoes that:
//
//	before = liquid - unpaid bills - remaining savings - buffer + today's expenses paid from liquid accounts
//	safe   = before / days remaining (integer division, as in SafeToSpend)
//	notify when today's expenses > safe
//
// Liquid balance, savings, buffer and days come from SafeToSpend. Expenses from
// accounts outside the liquid balance count as spending but are not added back,
// because they never lowered it. Bill payments are left out of both sides: the
// money was reserved, not discretionary. The unpaid bill total is computed here
// from LastPaidDueDate, so a paid bill is not deducted a second time.
//
// The balance is read before the expenses. An expense recorded in between
// raises the safe amount, so a race delays the warning to the next scan
// instead of sending a false one.
func (s *NotificationService) scanDailySpending(ctx context.Context, scan userScan) error {
	sts, err := s.planning.SafeToSpend(ctx, scan.user, scan.now)
	if err != nil {
		return err
	}
	bills, err := s.bills.List(ctx, scan.user.ID, true)
	if err != nil {
		return err
	}
	payday := calendarDate(nextPayday(scan.now, scan.user.Payday))
	var unpaid domain.Money
	for _, bill := range bills {
		if len(unpaidDueDates(bill, scan.today, payday)) > 0 {
			unpaid += bill.Amount
		}
	}
	dayStart := startOfDay(scan.now)
	spent, err := s.repo.SpendingExcludingBills(ctx, scan.user.ID, dayStart, dayStart.AddDate(0, 0, 1))
	if err != nil {
		return err
	}
	before := sts.LiquidBalance - unpaid - sts.RemainingSavingsCommitment - sts.MinimumBuffer + spent.Liquid
	safe := max(before/domain.Money(sts.DaysRemaining), 0)
	if spent.Total <= safe {
		return nil
	}
	message := fmt.Sprintf("Pengeluaran hari ini %s melebihi batas aman harian %s.", formatRupiah(spent.Total), formatRupiah(safe))
	return s.notify(ctx, scan, domain.NotificationDailySpending, scan.today.Format(time.DateOnly), message)
}

func (s *NotificationService) scanGoals(ctx context.Context, scan userScan) error {
	goals, err := s.goals.List(ctx, scan.user.ID, true)
	if err != nil {
		return err
	}
	for _, goal := range goals {
		if goal.TargetDate.IsZero() {
			continue
		}
		contributed, err := s.goals.ContributedTotal(ctx, scan.user.ID, goal.ID)
		if err != nil {
			return err
		}
		planned := plannedContribution(goal, calendarDate(goal.CreatedAt.In(scan.now.Location())), scan.today)
		if contributed >= planned {
			continue
		}
		message := fmt.Sprintf("Tabungan %s baru terkumpul %s dari rencana %s sampai hari ini.", goal.Name, formatRupiah(contributed), formatRupiah(planned))
		if err := s.notify(ctx, scan, domain.NotificationGoalBehind, goal.ID+":"+scan.today.Format("2006-01"), message); err != nil {
			return err
		}
	}
	return nil
}

// plannedContribution is target * days elapsed / days planned, rounded down.
func plannedContribution(goal domain.SavingGoal, created, today time.Time) domain.Money {
	target := calendarDate(goal.TargetDate)
	if !today.Before(target) {
		return goal.TargetAmount
	}
	day := 24 * time.Hour
	return proportionalMoney(goal.TargetAmount, int64(today.Sub(created)/day), int64(target.Sub(created)/day))
}

func (s *NotificationService) scanWeek(ctx context.Context, scan userScan) error {
	if scan.today.Weekday() != time.Monday {
		return nil
	}
	end := startOfDay(scan.now)
	start := end.AddDate(0, 0, -7)
	if !scan.user.CreatedAt.Before(end) {
		return nil // the account did not exist that week
	}
	income, expenses, err := s.transactions.CashFlowTotals(ctx, scan.user.ID, start, end)
	if err != nil {
		return err
	}
	year, week := start.ISOWeek()
	message := fmt.Sprintf("Minggu lalu pemasukan kamu %s dan pengeluaran kamu %s.", formatRupiah(income), formatRupiah(expenses))
	return s.notify(ctx, scan, domain.NotificationWeeklySummary, fmt.Sprintf("%d-W%02d", year, week), message)
}
