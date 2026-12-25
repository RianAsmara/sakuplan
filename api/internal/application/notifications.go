package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

const maxNotificationPage = 100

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

// scanUsers scans the given users. One user's failure or slowness does not stop
// the others; all failures are returned joined.
func (s *NotificationService) scanUsers(ctx context.Context, ids []string, at time.Time) error {
	var failures []error
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return errors.Join(append(failures, err)...)
		}
		userCtx, cancel := context.WithTimeout(ctx, scanUserTimeout)
		if err := s.ScanUser(userCtx, id, at); err != nil {
			failures = append(failures, fmt.Errorf("scan user %s: %w", id, err))
		}
		cancel()
	}
	return errors.Join(failures...)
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
	scan := userScan{user: user, now: now, today: domain.CalendarDate(now)}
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
		for _, due := range bill.UnpaidOccurrences(scan.today.AddDate(0, 0, bill.ReminderDays), scan.now.Location()) {
			if due.Before(scan.today) {
				continue // the reminder is for what is about to be due
			}
			message := fmt.Sprintf("Tagihan %s sebesar %s jatuh tempo pada %s.", bill.Name, formatRupiah(bill.Amount), formatIndonesianDate(due))
			if err := s.notify(ctx, scan, domain.NotificationBillReminder, bill.ID+":"+due.Format(time.DateOnly), message); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *NotificationService) scanBudget(ctx context.Context, scan userScan, prefs domain.NotificationPreferences) error {
	budget, err := s.budgets.GetActive(ctx, scan.user.ID, scan.today)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	start, end := datesIn(budget.StartDate, budget.EndDate, scan.now.Location())
	spent, err := s.transactions.UnbilledSpentByCategory(ctx, scan.user.ID, start, end)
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
//	before = safe until payday + today's expenses paid from liquid accounts
//	safe   = before / days remaining (integer division, as in SafeToSpend)
//	notify when today's expenses > safe
//
// Expenses from accounts outside the liquid balance count as spending but are
// not added back, because they never lowered it. Bill payments are left out of
// both sides: the money was reserved, not discretionary.
//
// The balance is read before the expenses. An expense recorded in between
// raises the safe amount, so a race delays the warning to the next scan
// instead of sending a false one.
func (s *NotificationService) scanDailySpending(ctx context.Context, scan userScan) error {
	sts, err := s.planning.SafeToSpend(ctx, scan.user, scan.now)
	if err != nil {
		return err
	}
	start, end := datesIn(scan.today, scan.today, scan.now.Location())
	spent, err := s.repo.SpendingExcludingBills(ctx, scan.user.ID, start, end)
	if err != nil {
		return err
	}
	before := sts.UntilPayday + spent.Liquid
	safe := max(before/domain.Money(sts.DaysRemaining), 0)
	if spent.Total <= safe {
		return nil
	}
	message := fmt.Sprintf("Pengeluaran hari ini %s melebihi batas aman harian %s.", formatRupiah(spent.Total), formatRupiah(safe))
	return s.notify(ctx, scan, domain.NotificationDailySpending, scan.today.Format(time.DateOnly), message)
}

// scanGoals looks at the payday cycle that ended last. A goal is behind when
// less than its commitment was contributed then, from any account. The cycle in
// which the commitment started and goals that reached their target are not
// judged.
func (s *NotificationService) scanGoals(ctx context.Context, scan userScan) error {
	goals, err := s.goals.List(ctx, scan.user.ID, true)
	if err != nil {
		return err
	}
	cycles := payCycles{s.transactions, s.budgets}
	cycle, err := cycles.at(ctx, scan.user, scan.now)
	if err != nil {
		return err
	}
	last := cycle.start.AddDate(0, 0, -1)
	// The payday names the cycle, also when its salary came earlier.
	payday := lastPayday(cycle.payday.AddDate(0, 0, -1), scan.user.Payday)
	first, err := cycles.startOf(ctx, scan.user, scan.now, payday)
	if err != nil {
		return err
	}
	start, end := datesIn(first, last, scan.now.Location())
	saved, err := s.goals.ContributedByGoal(ctx, scan.user.ID, start, end)
	if err != nil {
		return err
	}
	for _, goal := range goals {
		if saved[goal.ID] >= goal.MonthlyCommitment || !domain.CalendarDate(goal.CommitmentStartsOn).Before(payday) {
			continue
		}
		total, err := s.goals.ContributedTotal(ctx, scan.user.ID, goal.ID)
		if err != nil {
			return err
		}
		if total >= goal.TargetAmount {
			continue
		}
		message := fmt.Sprintf("Tabungan %s periode %s sampai %s terkumpul %s dari komitmen %s.", goal.Name, formatIndonesianDate(first), formatIndonesianDate(last), formatRupiah(saved[goal.ID]), formatRupiah(goal.MonthlyCommitment))
		if err := s.notify(ctx, scan, domain.NotificationGoalBehind, goal.ID+":"+payday.Format(time.DateOnly), message); err != nil {
			return err
		}
	}
	return nil
}

func (s *NotificationService) scanWeek(ctx context.Context, scan userScan) error {
	if scan.today.Weekday() != time.Monday {
		return nil
	}
	start, end := datesIn(scan.today.AddDate(0, 0, -7), scan.today.AddDate(0, 0, -1), scan.now.Location())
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
