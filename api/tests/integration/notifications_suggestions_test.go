//go:build integration

package integration_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/adapters/system"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

const (
	foodCategory      = "00000000-0000-4000-8000-000000000101"
	transportCategory = "00000000-0000-4000-8000-000000000102"
	billCategory      = "00000000-0000-4000-8000-000000000103"
	missingID         = "00000000-0000-4000-8000-00000000ffff"
)

// inboxSetup is one user with a 4.000.000 cash account and a payday on the 25th.
type inboxSetup struct {
	store        *postgres.Store
	ids          system.IDGenerator
	clock        fixedClock
	user         domain.User
	cash         domain.FinancialAccount
	users        *postgres.UserRepo
	accounts     *postgres.AccountRepo
	categories   *postgres.CategoryRepo
	transactions *postgres.TransactionRepo
	budgets      *postgres.BudgetRepo
	bills        *postgres.BillRepo
	goals        *postgres.GoalRepo
	inbox        *postgres.NotificationRepo
	suggestions  *postgres.SuggestionRepo
}

func newInboxSetup(t *testing.T, store *postgres.Store, now time.Time) *inboxSetup {
	t.Helper()
	s := &inboxSetup{store: store, ids: system.NewIDGenerator(), clock: fixedClock{now: now},
		users: postgres.NewUserRepo(store), accounts: postgres.NewAccountRepo(store), categories: postgres.NewCategoryRepo(store), transactions: postgres.NewTransactionRepo(store),
		budgets: postgres.NewBudgetRepo(store), bills: postgres.NewBillRepo(store), goals: postgres.NewGoalRepo(store), inbox: postgres.NewNotificationRepo(store), suggestions: postgres.NewSuggestionRepo(store)}
	s.user = createUser(t, s.users, s.ids, now.AddDate(-1, 0, 0))
	cash, err := application.NewAccountService(s.accounts, postgres.NewBillRepo(store), postgres.NewTransactionRepo(store), postgres.NewAuditRepo(store), store, s.clock, s.ids).Create(context.Background(), s.user.ID, application.CreateAccountInput{Name: "Cash", Type: domain.AccountCash, Currency: "IDR", InitialBalance: 4_000_000, Spendable: true})
	if err != nil {
		t.Fatal(err)
	}
	s.cash = cash
	return s
}

func (s *inboxSetup) spend(t *testing.T, categoryID string, amount domain.Money, at time.Time) {
	t.Helper()
	svc := application.NewTransactionService(s.transactions, s.accounts, s.categories, s.store, s.clock, s.ids)
	if _, err := svc.Create(context.Background(), s.user.ID, application.CreateTransactionInput{AccountID: s.cash.ID, CategoryID: categoryID, Amount: amount, OccurredAt: at, Type: domain.TransactionExpense, IdempotencyKey: s.ids.New()}); err != nil {
		t.Fatal(err)
	}
}

func (s *inboxSetup) activeBudget(t *testing.T, start time.Time, allocations map[string]domain.Money) domain.BudgetPeriod {
	t.Helper()
	svc := application.NewBudgetService(s.budgets, s.categories, s.bills, postgres.NewAuditRepo(s.store), s.store, s.clock, s.ids)
	draft, err := svc.CreateDraft(context.Background(), s.user.ID, application.CreateBudgetInput{StartDate: start, EndDate: start.AddDate(0, 1, -1), ExpectedIncome: 5_000_000, Allocations: allocations})
	if err != nil {
		t.Fatal(err)
	}
	active, err := svc.Activate(context.Background(), s.user, draft.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	return active
}

func TestPostgresNotificationScanAndInbox(t *testing.T) {
	pool, cleanup := startPostgresPool(t)
	defer cleanup()
	store := postgres.NewStore(pool)
	ctx := context.Background()
	jakarta := time.FixedZone("WIB", 7*3600)
	// Monday, 4 days up to and including payday.
	now := time.Date(2026, 6, 22, 9, 0, 0, 0, jakarta)
	s := newInboxSetup(t, store, now)
	planning := application.NewPlanningService(s.accounts, s.budgets, s.bills, s.goals, s.transactions, s.clock)
	svc := application.NewNotificationService(s.inbox, s.users, s.budgets, s.bills, s.goals, s.categories, s.transactions, planning, s.clock, s.ids)

	s.activeBudget(t, time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), map[string]domain.Money{foodCategory: 1_000_000, transportCategory: 100_000})
	billService := application.NewBillService(s.bills, s.accounts, s.categories, s.transactions, postgres.NewAuditRepo(s.store), s.store, s.clock, s.ids)
	var paid domain.RecurringBill
	for _, name := range []string{"Internet", "Listrik"} {
		bill, err := billService.Create(ctx, s.user, domain.RecurringBill{Name: name, Amount: 400_000, DueDay: 24, CategoryID: billCategory, AccountID: s.cash.ID, ReminderDays: 3})
		if err != nil {
			t.Fatal(err)
		}
		paid = bill
	}
	if _, err := billService.MarkPaid(ctx, s.user.ID, application.MarkBillPaidInput{BillID: paid.ID, DueDate: time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC), IdempotencyKey: "pay-listrik-june"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.goals.Create(ctx, domain.SavingGoal{ID: s.ids.New(), UserID: s.user.ID, Name: "Laptop", TargetAmount: 1_000_000, TargetDate: time.Date(2026, 7, 2, 0, 0, 0, 0, time.UTC), MonthlyCommitment: 100_000, Status: domain.GoalActive, CommitmentStartsOn: now.AddDate(0, 0, -60), CreatedAt: now.AddDate(0, 0, -60), UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	s.spend(t, transportCategory, 100_001, time.Date(2026, 6, 15, 0, 30, 0, 0, jakarta))
	s.spend(t, foodCategory, 900_000, now)

	// The balance is 4.000.000 - 400.000 paid - 100.001 - 900.000 = 2.599.999.
	// Minus the unpaid 400.000 and the 100.000 for Laptop, plus the 900.000 of today,
	// is 2.999.999, or 749.999 a day.
	want := map[domain.NotificationType]string{
		domain.NotificationBillReminder:   "Tagihan Internet sebesar Rp400.000 jatuh tempo pada 24 Juni 2026.",
		domain.NotificationBudget80:       "Pengeluaran Makanan dan Minuman sudah mencapai Rp900.000 dari alokasi Rp1.000.000.",
		domain.NotificationBudgetExceeded: "Pengeluaran Transportasi sebesar Rp100.001 sudah melebihi alokasi Rp100.000.",
		domain.NotificationDailySpending:  "Pengeluaran hari ini Rp900.000 melebihi batas aman harian Rp749.999.",
		domain.NotificationGoalBehind:     "Tabungan Laptop periode 25 April 2026 sampai 24 Mei 2026 terkumpul Rp0 dari komitmen Rp100.000.",
		domain.NotificationWeeklySummary:  "Minggu lalu pemasukan kamu Rp0 dan pengeluaran kamu Rp100.001.",
	}
	// 51 users take two jobs. Three workers race for them.
	for i := range 50 {
		other := s.user
		other.ID, other.Email = s.ids.New(), fmt.Sprintf("other%d@example.com", i)
		if _, err := s.users.Create(ctx, other); err != nil {
			t.Fatal(err)
		}
	}
	jobs := postgres.NewJobRepo(store)
	scanner := application.NewNotificationScanner(svc, jobs, s.clock, s.ids)
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			runner := application.NewJobRunner(jobs, s.clock, s.ids, slog.New(slog.NewTextHandler(io.Discard, nil)), map[string]application.JobHandler{domain.JobNotificationScan: scanner.HandleJob}, []application.PeriodicJob{application.NotificationScanPeriodic})
			for {
				found, err := runner.RunOnce(ctx)
				if err != nil {
					t.Error(err)
				}
				if !found || err != nil {
					return
				}
			}
		})
	}
	wg.Wait()
	var succeeded, others, summaries int
	if err := pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status='succeeded'), count(*) FILTER (WHERE status<>'succeeded') FROM background_jobs`).Scan(&succeeded, &others); err != nil {
		t.Fatal(err)
	}
	if succeeded != 2 || others != 0 {
		t.Fatalf("jobs: %d succeeded, %d did not; want 2 and 0", succeeded, others)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE type='weekly_summary'`).Scan(&summaries); err != nil {
		t.Fatal(err)
	}
	if summaries != 51 {
		t.Fatalf("weekly summaries = %d, want one for each of 51 users", summaries)
	}

	got := map[domain.NotificationType]string{}
	cursor, pages, total := "", 0, 0
	for {
		page, err := svc.List(ctx, s.user.ID, domain.Page{Limit: 4, Cursor: cursor})
		if err != nil {
			t.Fatal(err)
		}
		if page.UnreadCount != int64(len(want)) {
			t.Fatalf("unread = %d, want %d", page.UnreadCount, len(want))
		}
		for _, n := range page.Items {
			got[n.Type] = n.Message
			total++
		}
		pages++
		if cursor = page.NextCursor; cursor == "" {
			break
		}
	}
	if pages != 2 || total != len(want) {
		t.Fatalf("got %d notifications on %d pages: %v", total, pages, got)
	}
	for kind, message := range want {
		if got[kind] != message {
			t.Errorf("%s = %q, want %q", kind, got[kind], message)
		}
	}

	page, err := svc.List(ctx, s.user.ID, domain.Page{Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	id := page.Items[0].ID
	first, err := s.inbox.MarkRead(ctx, s.user.ID, id, now)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.inbox.MarkRead(ctx, s.user.ID, id, now.Add(time.Hour))
	if err != nil || first.ReadAt == nil || !first.ReadAt.Equal(*second.ReadAt) {
		t.Fatalf("read time changed: %v then %v (%v)", first.ReadAt, second.ReadAt, err)
	}
	if _, err := s.inbox.MarkRead(ctx, missingID, id, now); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected not found for another user, got %v", err)
	}
	if _, err := svc.List(ctx, s.user.ID, domain.Page{Cursor: "not-a-uuid"}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid cursor, got %v", err)
	}

	prefs := domain.NotificationPreferences{Budget80: true, GoalBehind: true}
	for range 2 {
		if _, err := svc.UpdatePreferences(ctx, s.user.ID, prefs); err != nil {
			t.Fatal(err)
		}
	}
	if stored, prefsErr := svc.Preferences(ctx, s.user.ID); prefsErr != nil || stored != prefs {
		t.Fatalf("preferences = %+v, %v", stored, prefsErr)
	}
}

func TestPostgresActiveUserPagesAndConsent(t *testing.T) {
	store, cleanup := startPostgres(t)
	defer cleanup()
	ctx := context.Background()
	now := time.Date(2026, 6, 22, 0, 0, 0, 0, time.UTC)
	s := newInboxSetup(t, store, now)
	for i, status := range []domain.UserStatus{domain.UserStatusActive, domain.UserStatusActive, domain.UserStatusDeletionPending} {
		user := s.user
		user.ID, user.Email, user.Status = s.ids.New(), fmt.Sprintf("user%d@example.com", i), status
		if _, err := s.users.Create(ctx, user); err != nil {
			t.Fatal(err)
		}
	}
	first, err := s.inbox.ActiveUserIDs(ctx, "", 2)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.inbox.ActiveUserIDs(ctx, first[len(first)-1], 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 2 || len(second) != 1 {
		t.Fatalf("expected 2 then 1 active users, got %v then %v", first, second)
	}

	if _, err := application.NewUserService(s.users, postgres.NewAuditRepo(store), s.clock, s.ids).Update(ctx, s.user.ID, application.UpdateProfileInput{DisplayName: "A", Currency: "IDR", Timezone: "Asia/Jakarta", Payday: 1, AIConsent: true}); err != nil {
		t.Fatal(err)
	}
	stored, err := s.users.GetByID(ctx, s.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !stored.AIConsent || stored.AIConsentVersion != domain.AIConsentVersion || stored.AIConsentAt == nil || !stored.AIConsentAt.Equal(now) {
		t.Fatalf("consent not stored: %+v", stored)
	}
}

type countingExplainer struct {
	calls atomic.Int32
	// hold keeps each call open long enough for concurrent listings to overlap.
	hold func()
}

func (e *countingExplainer) Explain(context.Context, ports.SuggestionFacts) (string, error) {
	e.calls.Add(1)
	if e.hold != nil {
		e.hold()
	}
	return "Penjelasan.", nil
}

// recordingSetter stands in for BudgetService.SetAllocation: like the real one
// it opens its own unit of work and locks the budget. The draft budget it
// creates shows whether its write was committed or rolled back.
type recordingSetter struct{ s *inboxSetup }

func (r recordingSetter) SetAllocation(ctx context.Context, userID, budgetID, _ string, amount domain.Money) (domain.BudgetPeriod, error) {
	var out domain.BudgetPeriod
	err := r.s.store.WithinTransaction(ctx, func(txctx context.Context) error {
		if err := r.s.suggestions.LockActiveBudget(txctx, userID, budgetID); err != nil {
			return err
		}
		day := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
		var err error
		out, err = r.s.budgets.Create(txctx, domain.BudgetPeriod{ID: r.s.ids.New(), UserID: userID, StartDate: day, EndDate: day, ExpectedIncome: amount, Status: domain.BudgetDraft, Source: domain.BudgetManual, CreatedAt: day, UpdatedAt: day})
		return err
	})
	return out, err
}

func TestPostgresSuggestions(t *testing.T) {
	store, cleanup := startPostgres(t)
	defer cleanup()
	ctx := context.Background()
	now := time.Date(2026, 10, 10, 3, 0, 0, 0, time.UTC)
	s := newInboxSetup(t, store, now)
	user := s.user
	user.AIConsent, user.AIConsentVersion, user.AIConsentAt = true, domain.AIConsentVersion, &now
	if _, err := s.users.UpdateProfile(ctx, user); err != nil {
		t.Fatal(err)
	}
	s.activeBudget(t, time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), map[string]domain.Money{foodCategory: 100_000})
	july := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	s.spend(t, foodCategory, 600_000, july)
	s.spend(t, transportCategory, 300_000, july)

	// While the provider is being called, another connection must be able to
	// lock the budget: List may not hold its transaction open.
	explainer := &countingExplainer{}
	budget, err := s.budgets.GetActive(ctx, s.user.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	explainer.hold = func() {
		lockCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if err := store.WithinTransaction(lockCtx, func(txctx context.Context) error {
			return s.suggestions.LockActiveBudget(txctx, s.user.ID, budget.ID)
		}); err != nil {
			t.Errorf("budget locked during the AI call: %v", err)
		}
	}
	svc := application.NewSuggestionService(s.suggestions, s.users, s.budgets, s.bills, s.categories, s.transactions, recordingSetter{s}, explainer, application.DefaultExplanationLimits(), store, s.clock, s.ids)

	results := make([][]application.ExplainedSuggestion, 8)
	var wg sync.WaitGroup
	for i := range results {
		wg.Go(func() {
			items, err := svc.List(ctx, s.user.ID)
			if err != nil {
				t.Error(err)
			}
			results[i] = items
		})
	}
	wg.Wait()
	for _, items := range results {
		if len(items) != 2 || items[0].ID != results[0][0].ID || items[1].ID != results[0][1].ID {
			t.Fatalf("concurrent listings disagree: %+v vs %+v", items, results[0])
		}
	}
	if calls := explainer.calls.Load(); calls != 2 {
		t.Fatalf("expected one AI call per suggestion, got %d", calls)
	}
	items, err := svc.List(ctx, s.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	food, transport := items[0], items[1]
	if food.SuggestedAmount != 200_000 || food.CurrentAmount != 100_000 || food.Source != domain.ExplanationAI || transport.Kind != domain.SuggestionNew || transport.CategoryName != "Transportasi" {
		t.Fatalf("unexpected suggestions: %+v", items)
	}

	// Concurrent applies: one wins, the losers roll back their allocation write.
	var applied, conflicts atomic.Int32
	for range 4 {
		wg.Go(func() {
			switch _, err := svc.Apply(ctx, s.user.ID, food.ID); {
			case err == nil:
				applied.Add(1)
			case errors.Is(err, domain.ErrConflict):
				conflicts.Add(1)
			default:
				t.Errorf("apply: %v", err)
			}
		})
	}
	wg.Wait()
	budgets, err := s.budgets.List(ctx, s.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if applied.Load() != 1 || conflicts.Load() != 3 || len(budgets) != 2 {
		t.Fatalf("applied %d, conflicts %d, budgets %d", applied.Load(), conflicts.Load(), len(budgets))
	}

	if _, err := svc.Apply(ctx, missingID, transport.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected not found for another user, got %v", err)
	}
	// More spending changes the amount: a new row replaces the pending one.
	s.spend(t, transportCategory, 300_000, july)
	items, err = svc.List(ctx, s.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID == transport.ID {
		t.Fatalf("unexpected suggestions after new spending: %+v", items)
	}
	if old, err := s.suggestions.Get(ctx, s.user.ID, transport.ID); err != nil || old.Status != domain.SuggestionSuperseded {
		t.Fatalf("old suggestion = %+v, %v", old, err)
	}
	if err := svc.Dismiss(ctx, s.user.ID, items[0].ID); err != nil {
		t.Fatal(err)
	}
	if items, err = svc.List(ctx, s.user.ID); err != nil || len(items) != 0 {
		t.Fatalf("dismissed suggestion returned: %+v, %v", items, err)
	}

	// The quota is atomic and per day.
	var reserved atomic.Int32
	for range 10 {
		wg.Go(func() {
			ok, err := s.suggestions.ReserveAICall(ctx, s.user.ID, now.AddDate(0, 0, 1), 3)
			if err != nil {
				t.Error(err)
			}
			if ok {
				reserved.Add(1)
			}
		})
	}
	wg.Wait()
	if reserved.Load() != 3 {
		t.Fatalf("reserved %d calls, want 3", reserved.Load())
	}
}
