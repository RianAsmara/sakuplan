//go:build integration

package integration_test

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/adapters/ratelimit"
	"github.com/sakuplan/api/internal/adapters/security"
	"github.com/sakuplan/api/internal/adapters/system"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/testkit"
)

type failingAudits struct{ err error }

func (a failingAudits) Append(context.Context, domain.AuditEvent) error { return a.err }

// seedFullUser creates a user with at least one row in every user-owned table,
// including the self-references in financial_transactions and refresh_sessions.
func seedFullUser(t *testing.T, store *postgres.Store, clock fixedClock, email string) domain.User {
	t.Helper()
	ctx := context.Background()
	ids := system.NewIDGenerator()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	users, accounts, categories := postgres.NewUserRepo(store), postgres.NewAccountRepo(store), postgres.NewCategoryRepo(store)
	transactions, bills, audits := postgres.NewTransactionRepo(store), postgres.NewBillRepo(store), postgres.NewAuditRepo(store)
	access, err := security.NewJWTManager(security.JWTConfig{Secret: "01234567890123456789012345678901", Issuer: "sakuplan", Audience: "mobile", TTL: 15 * time.Minute})
	must(err)
	auth, err := application.NewAuthService(users, postgres.NewSessionRepo(store), audits, testkit.Hasher{}, access, security.NewRefreshManager(), ratelimit.NewMemory(5, 15*time.Minute), ratelimit.NewMemory(100, 15*time.Minute), store, clock, ids, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	pair, err := auth.Register(ctx, application.RegisterInput{Email: email, Password: "strong-password", DisplayName: "Test", IPAddress: "127.0.0.1", AcceptedTermsVersion: "1", AcceptedPrivacyVersion: "1"})
	must(err)
	_, err = auth.Refresh(ctx, pair.RefreshToken, "test", "127.0.0.1")
	must(err)
	user := pair.User

	account, err := application.NewAccountService(accounts, postgres.NewBillRepo(store), postgres.NewTransactionRepo(store), postgres.NewAuditRepo(store), store, clock, ids).Create(ctx, user.ID, application.CreateAccountInput{Name: "Cash", Type: domain.AccountCash, Currency: "IDR", InitialBalance: 1_000_000, Spendable: true})
	must(err)
	category, err := categories.Create(ctx, domain.Category{ID: ids.New(), UserID: user.ID, Name: "Kopi", Kind: domain.CategoryExpense, CreatedAt: clock.now, UpdatedAt: clock.now})
	must(err)
	ledger := application.NewTransactionService(transactions, accounts, categories, store, clock, ids)
	expense, err := ledger.Create(ctx, user.ID, application.CreateTransactionInput{AccountID: account.ID, CategoryID: category.ID, Amount: 50_000, OccurredAt: clock.now, Type: domain.TransactionExpense, IdempotencyKey: "seed-expense"})
	must(err)
	_, err = ledger.Reverse(ctx, user.ID, expense.ID, application.ReverseTransactionInput{Reason: "test", IdempotencyKey: "seed-reversal"})
	must(err)
	draft, err := application.NewBudgetService(postgres.NewBudgetRepo(store), categories, bills, audits, store, clock, ids).CreateDraft(ctx, user.ID, application.CreateBudgetInput{StartDate: clock.now, EndDate: clock.now, ExpectedIncome: 1000, Allocations: map[string]domain.Money{category.ID: 100}})
	must(err)
	billService := application.NewBillService(bills, accounts, categories, transactions, postgres.NewAuditRepo(store), store, clock, ids)
	bill, err := billService.Create(ctx, user, domain.RecurringBill{Name: "Listrik", Amount: 1000, DueDay: clock.now.Day(), CategoryID: category.ID, AccountID: account.ID})
	must(err)
	_, err = billService.MarkPaid(ctx, user.ID, application.MarkBillPaidInput{BillID: bill.ID, DueDate: clock.now, IdempotencyKey: "seed-bill-paid"})
	must(err)
	_, err = billService.SetActive(ctx, user, bill.ID, false)
	must(err)
	goalService := application.NewGoalService(postgres.NewGoalRepo(store), accounts, transactions, postgres.NewAuditRepo(store), store, clock, ids)
	goal, err := goalService.Create(ctx, user, domain.SavingGoal{Name: "Liburan", TargetAmount: 1_000_000})
	must(err)
	_, err = goalService.Contribute(ctx, user.ID, application.ContributeInput{GoalID: goal.ID, AccountID: account.ID, Amount: 10_000, OccurredAt: clock.now, IdempotencyKey: "seed-contribution"})
	must(err)

	inbox, suggestions := postgres.NewNotificationRepo(store), postgres.NewSuggestionRepo(store)
	must(inbox.SavePreferences(ctx, user.ID, domain.DefaultNotificationPreferences(), clock.now))
	must(inbox.Add(ctx, domain.Notification{ID: ids.New(), UserID: user.ID, Type: domain.NotificationGoalBehind, Message: "Tabungan Liburan tertinggal.", DedupeKey: "seed", CreatedAt: clock.now}))
	_, err = suggestions.SyncPending(ctx, user.ID, []domain.BudgetSuggestion{{ID: ids.New(), BudgetPeriodID: draft.ID, CategoryID: category.ID, Kind: domain.SuggestionUpdate, ReasonCode: domain.ReasonSpendingAbove, AverageAmount: 10_000, CurrentAmount: 100, SuggestedAmount: 10_000}}, clock.now)
	must(err)
	_, err = suggestions.ReserveAICall(ctx, user.ID, clock.now, 1)
	must(err)
	return user
}

// countUserRows counts a user's rows in every table that has a user_id column,
// plus the two that hang off such a table.
func countUserRows(t *testing.T, pool *pgxpool.Pool, userID string) map[string]int {
	t.Helper()
	ctx := context.Background()
	rows, err := pool.Query(ctx, `SELECT table_name FROM information_schema.columns WHERE table_schema='public' AND column_name='user_id' ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	queries := map[string]string{
		"transaction_entries": `SELECT count(*) FROM transaction_entries e JOIN financial_accounts a ON a.id=e.account_id WHERE a.user_id=$1`,
		"budget_allocations":  `SELECT count(*) FROM budget_allocations a JOIN budget_periods b ON b.id=a.budget_period_id WHERE b.user_id=$1`,
	}
	for rows.Next() {
		var table string
		if err = rows.Scan(&table); err != nil {
			t.Fatal(err)
		}
		queries[table] = `SELECT count(*) FROM ` + table + ` WHERE user_id=$1`
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for table, query := range queries {
		var n int
		if err = pool.QueryRow(ctx, query, userID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		counts[table] = n
	}
	return counts
}

func TestPostgresAccountDeletion(t *testing.T) {
	pool, cleanup := startPostgresPool(t)
	defer cleanup()
	store := postgres.NewStore(pool)

	ctx := context.Background()
	now := time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC)
	users, jobs := postgres.NewUserRepo(store), postgres.NewJobRepo(store)
	leaving := seedFullUser(t, store, fixedClock{now: now}, "leaving@example.com")
	staying := seedFullUser(t, store, fixedClock{now: now}, "staying@example.com")
	stayingBefore, leavingBefore := countUserRows(t, pool, staying.ID), countUserRows(t, pool, leaving.ID)
	for table, n := range leavingBefore {
		if n == 0 {
			t.Errorf("%s holds user data but seedFullUser creates none: seed it there and add it to userDataTables", table)
		}
	}
	newService := func(audits domain.AuditRepository, at time.Time) *application.AccountDeletionService {
		return application.NewAccountDeletionService(users, postgres.NewSessionRepo(store), postgres.NewUserDataRepo(store), jobs, audits, testkit.Hasher{}, &testkit.Google{}, ratelimit.NewMemory(5, 15*time.Minute), store, fixedClock{now: at}, system.NewIDGenerator(), 720*time.Hour)
	}
	audits := postgres.NewAuditRepo(store)
	confirmed := application.RequestDeletionInput{Confirmation: "HAPUS", Password: "strong-password"}

	// A failed request leaves nothing behind.
	errAudit := errors.New("audit unavailable")
	if _, err := newService(failingAudits{errAudit}, now).Request(ctx, leaving.ID, confirmed); !errors.Is(err, errAudit) {
		t.Fatalf("expected the audit error, got %v", err)
	}
	if u, err := users.GetByID(ctx, leaving.ID); err != nil || u.Status != domain.UserStatusActive {
		t.Fatalf("expected the user to stay active, got %+v, error %v", u, err)
	}

	scheduledFor, err := newService(audits, now).Request(ctx, leaving.ID, confirmed)
	if err != nil {
		t.Fatal(err)
	}
	if sessions, listErr := postgres.NewSessionRepo(store).ListActive(ctx, leaving.ID, now); listErr != nil || len(sessions) != 0 {
		t.Fatalf("expected every session to be revoked, got %+v, error %v", sessions, listErr)
	}

	// The last step of the purge fails: everything has to come back.
	if err = newService(failingAudits{errAudit}, scheduledFor).Purge(ctx, leaving.ID); !errors.Is(err, errAudit) {
		t.Fatalf("expected the audit error, got %v", err)
	}
	if got := countUserRows(t, pool, leaving.ID); !maps.Equal(got, leavingBefore) {
		t.Fatalf("a failed purge must roll back entirely: before %v, after %v", leavingBefore, got)
	}
	if u, getErr := users.GetByID(ctx, leaving.ID); getErr != nil || u.Status != domain.UserStatusDeletionPending || u.Email != "leaving@example.com" {
		t.Fatalf("a failed purge must keep the user, got %+v, error %v", u, getErr)
	}

	// The worker picks the job up when it is due, and not before.
	runAt := func(at time.Time) bool {
		t.Helper()
		service := newService(audits, at)
		runner := application.NewJobRunner(jobs, fixedClock{now: at}, system.NewIDGenerator(), slog.New(slog.DiscardHandler), map[string]application.JobHandler{domain.JobAccountDeletion: service.HandleJob}, nil)
		found, runErr := runner.RunOnce(ctx)
		if runErr != nil {
			t.Fatal(runErr)
		}
		return found
	}
	if runAt(scheduledFor.Add(-time.Second)) {
		t.Fatal("the purge ran before the grace period ended")
	}
	if !runAt(scheduledFor) {
		t.Fatal("the purge job was not claimed")
	}
	var status, lastError string
	if err = pool.QueryRow(ctx, `SELECT status::text,last_error FROM background_jobs WHERE kind='account_deletion'`).Scan(&status, &lastError); err != nil || status != "succeeded" {
		t.Fatalf("unexpected job outcome %q %q, error %v", status, lastError, err)
	}
	if got := slices.Max(slices.Collect(maps.Values(countUserRows(t, pool, leaving.ID)))); got != 0 {
		t.Fatalf("user data survived the purge: %v", countUserRows(t, pool, leaving.ID))
	}
	deleted, err := users.GetByID(ctx, leaving.ID)
	if err != nil {
		t.Fatal(err)
	}
	if deleted.Status != domain.UserStatusDeleted || deleted.Email != "deleted-"+leaving.ID+"@deleted.invalid" || deleted.DisplayName != "" || deleted.PasswordHash != "" {
		t.Fatalf("user was not anonymized: %+v", deleted)
	}
	var auditRows int
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE target_id=$1 AND action IN ('user.registered','user.deletion_requested','user.deleted')`, leaving.ID).Scan(&auditRows); err != nil || auditRows != 3 {
		t.Fatalf("expected the audit trail to remain, got %d rows, error %v", auditRows, err)
	}

	// Repeating the purge changes nothing; an active account is refused.
	if err = newService(audits, scheduledFor.Add(time.Hour)).Purge(ctx, leaving.ID); err != nil {
		t.Fatalf("expected a repeated purge to be harmless, got %v", err)
	}
	if again, getErr := users.GetByID(ctx, leaving.ID); getErr != nil || again != deleted {
		t.Fatalf("a repeated purge changed the user: %+v, error %v", again, getErr)
	}
	if err = newService(audits, scheduledFor).Purge(ctx, staying.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected an active account to be refused, got %v", err)
	}
	if got := countUserRows(t, pool, staying.ID); !maps.Equal(got, stayingBefore) {
		t.Fatalf("another user's data changed: before %v, after %v", stayingBefore, got)
	}
	if u, getErr := users.GetByID(ctx, staying.ID); getErr != nil || u.Email != "staying@example.com" || u.Status != domain.UserStatusActive {
		t.Fatalf("another user changed: %+v, error %v", u, getErr)
	}
}

func TestPostgresSetPasswordHash(t *testing.T) {
	pool, cleanup := startPostgresPool(t)
	defer cleanup()
	store, clock := postgres.NewStore(pool), fixedClock{now: time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC)}
	ctx := context.Background()
	user := seedFullUser(t, store, clock, "password@example.com")
	other := seedFullUser(t, store, clock, "other-password@example.com")
	users := postgres.NewUserRepo(store)
	if err := users.SetPasswordHash(ctx, user.ID, "new-hash", clock.now); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]bool{user.ID: true, other.ID: false} {
		if got, err := users.GetByID(ctx, id); err != nil || (got.PasswordHash == "new-hash") != want {
			t.Errorf("user %s: changed = %v, want %v (%v)", id, !want, want, err)
		}
	}
	if err := users.RequestDeletion(ctx, user.ID, clock.now); err != nil {
		t.Fatal(err)
	}
	if err := users.SetPasswordHash(ctx, user.ID, "newer-hash", clock.now); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("user awaiting deletion: %v, want ErrConflict", err)
	}
}

func TestPostgresStartOver(t *testing.T) {
	pool, cleanup := startPostgresPool(t)
	defer cleanup()
	store, clock := postgres.NewStore(pool), fixedClock{now: time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC)}
	ctx, users := context.Background(), postgres.NewUserRepo(store)
	user, other := seedFullUser(t, store, clock, "again@example.com"), seedFullUser(t, store, clock, "other@example.com")
	if _, err := pool.Exec(ctx, `UPDATE users SET payday=7,minimum_buffer=5000,buffer_released_on='2026-08-05',onboarding_status='completed',onboarding_key='k',onboarding_request_hash='h',ai_consent=true`); err != nil {
		t.Fatal(err)
	}
	before, otherBefore := countUserRows(t, pool, user.ID), countUserRows(t, pool, other.ID)
	otherUser, err := users.GetByID(ctx, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	service := func(audits domain.AuditRepository) *application.AccountDeletionService {
		return application.NewAccountDeletionService(users, postgres.NewSessionRepo(store), postgres.NewUserDataRepo(store), postgres.NewJobRepo(store), audits, testkit.Hasher{}, &testkit.Google{}, ratelimit.NewMemory(5, 15*time.Minute), store, clock, system.NewIDGenerator(), time.Hour)
	}
	confirmed := application.RequestDeletionInput{Confirmation: "KOSONGKAN", Password: "strong-password"}

	// The last step fails: everything has to come back.
	errAudit := errors.New("audit unavailable")
	if _, err = service(failingAudits{errAudit}).StartOver(ctx, user.ID, confirmed); !errors.Is(err, errAudit) {
		t.Fatalf("expected the audit error, got %v", err)
	}
	if got := countUserRows(t, pool, user.ID); !maps.Equal(got, before) {
		t.Fatalf("a failure must roll back entirely: before %v, after %v", before, got)
	}

	for range 2 {
		got, startErr := service(postgres.NewAuditRepo(store)).StartOver(ctx, user.ID, confirmed)
		if startErr != nil {
			t.Fatal(startErr)
		}
		if got.Payday != 25 || got.MinimumBuffer != 0 || got.BufferReleasedOn != nil || got.Onboarding != (domain.OnboardingState{Status: domain.OnboardingPending}) || got.Email != user.Email || got.DisplayName != user.DisplayName || !got.AIConsent || got.Status != domain.UserStatusActive {
			t.Errorf("user after starting over: %+v", got)
		}
	}
	for table, n := range countUserRows(t, pool, user.ID) {
		want := 0
		if table == "refresh_sessions" || table == "ai_usage" {
			want = before[table]
		}
		if n != want {
			t.Errorf("%s has %d rows, want %d", table, n, want)
		}
	}
	if got := countUserRows(t, pool, other.ID); !maps.Equal(got, otherBefore) {
		t.Errorf("another user's data changed: before %v, after %v", otherBefore, got)
	}
	if got, getErr := users.GetByID(ctx, other.ID); getErr != nil || !reflect.DeepEqual(got, otherUser) {
		t.Errorf("another user changed: %+v, %v", got, getErr)
	}
}
