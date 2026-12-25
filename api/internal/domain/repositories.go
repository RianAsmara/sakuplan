package domain

import (
	"context"
	"time"
)

type UserRepository interface {
	Create(context.Context, User) (User, error)
	GetByID(context.Context, string) (User, error)
	GetByEmail(context.Context, string) (User, error)
	GetByGoogleSubject(context.Context, string) (User, error)
	// GetForUpdate locks the user until the surrounding unit of work ends.
	GetForUpdate(context.Context, string) (User, error)
	// UpdateProfile leaves BufferReleasedOn and Onboarding as they are.
	UpdateProfile(context.Context, User) (User, error)
	// ReleaseBuffer sets BufferReleasedOn to today and RestoreBuffer clears it.
	// They report false when it already was released since the given day, or was
	// not. All are calendar dates of the user.
	ReleaseBuffer(ctx context.Context, userID string, today, since, at time.Time) (bool, error)
	RestoreBuffer(ctx context.Context, userID string, since, at time.Time) (bool, error)
	SetOnboarding(ctx context.Context, userID string, state OnboardingState, at time.Time) error
	// RequestDeletion returns ErrConflict unless the user is active.
	RequestDeletion(ctx context.Context, userID string, at time.Time) error
	// StartOver puts the payday, buffer and onboarding back to those of a new
	// user. It returns ErrConflict unless the user is active.
	StartOver(ctx context.Context, userID string, at time.Time) error
	// SetPasswordHash returns ErrConflict unless the user is active.
	SetPasswordHash(ctx context.Context, userID, hash string, at time.Time) error
	// LinkGoogle returns ErrConflict unless the user is active and has no Google
	// account yet, and when another user has this one.
	LinkGoogle(ctx context.Context, userID, subject string, at time.Time) error
	// Anonymize returns ErrConflict unless the user is awaiting deletion.
	Anonymize(ctx context.Context, userID string, at time.Time) error
}

type SessionRepository interface {
	Create(context.Context, RefreshSession) (RefreshSession, error)
	GetByTokenHash(context.Context, string) (RefreshSession, error)
	Rotate(context.Context, string, RefreshSession, time.Time) (RefreshSession, error)
	Revoke(context.Context, string, time.Time) error
	RevokeFamily(context.Context, string, time.Time) error
	// RevokeFamilyForUser returns ErrNotFound when the family is not the user's.
	RevokeFamilyForUser(ctx context.Context, userID, familyID string, at time.Time) error
	// ListActive returns the user's live sessions, most recently active first.
	ListActive(ctx context.Context, userID string, now time.Time) ([]Session, error)
	RevokeAllForUser(context.Context, string, time.Time) error
}

type AccountRepository interface {
	Create(context.Context, FinancialAccount) (FinancialAccount, error)
	Get(context.Context, string, string) (FinancialAccount, error)
	// GetForEntry also keeps the account from being archived or edited until the
	// surrounding unit of work ends. Use it before booking money on an account.
	GetForEntry(context.Context, string, string) (FinancialAccount, error)
	// GetForUpdate also waits for bookings in progress and holds off new ones.
	GetForUpdate(context.Context, string, string) (FinancialAccount, error)
	List(context.Context, string, bool) ([]FinancialAccount, error)
	Update(context.Context, FinancialAccount) (FinancialAccount, error)
	Archive(context.Context, string, string, time.Time) error
	Restore(context.Context, string, string, time.Time) error
	Balance(context.Context, string, string) (Money, error)
	LiquidBalance(context.Context, string) (Money, error)
}

type CategoryRepository interface {
	Create(context.Context, Category) (Category, error)
	Get(context.Context, string, string) (Category, error)
	List(context.Context, string, CategoryKind, bool) ([]Category, error)
	Update(context.Context, Category) (Category, error)
	Archive(context.Context, string, string, time.Time) error
}

type TransactionRepository interface {
	Create(context.Context, Transaction) (Transaction, error)
	// Reverse stores the reversal, links it to the original and voids the bill
	// occurrence the original paid, all in one transaction. It returns
	// ErrConflict when the original is already reversed.
	Reverse(context.Context, string, Transaction) (Transaction, error)
	Get(context.Context, string, string) (Transaction, error)
	GetByIdempotency(context.Context, string, string, string) (Transaction, error)
	List(context.Context, string, Page) ([]Transaction, string, error)
	SpentByCategory(context.Context, string, time.Time, time.Time) (map[string]Money, error)
	// UnbilledSpentByCategory leaves out payments of registered bills.
	UnbilledSpentByCategory(context.Context, string, time.Time, time.Time) (map[string]Money, error)
	CashFlowTotals(context.Context, string, time.Time, time.Time) (Money, Money, error)
	// IncomeTimes lists when income of a category came in from start up to but
	// not including end, the oldest first. Reversed income is left out.
	IncomeTimes(ctx context.Context, userID, categoryID string, start, end time.Time) ([]time.Time, error)
	CashFlowTrend(context.Context, string, time.Time, time.Time, string) ([]TrendPoint, error)
}

type BudgetRepository interface {
	Create(context.Context, BudgetPeriod) (BudgetPeriod, error)
	Get(context.Context, string, string) (BudgetPeriod, error)
	// GetForUpdate locks the budget until the surrounding unit of work ends.
	GetForUpdate(context.Context, string, string) (BudgetPeriod, error)
	SetAllocation(context.Context, string, BudgetAllocation, time.Time) (BudgetPeriod, error)
	GetActive(context.Context, string, time.Time) (BudgetPeriod, error)
	// ListReserving returns the active budgets that began by today and end on
	// endedFrom or later. Both are calendar dates.
	ListReserving(ctx context.Context, userID string, today, endedFrom time.Time) ([]BudgetPeriod, error)
	Activate(context.Context, string, string, time.Time) (BudgetPeriod, error)
	// Close returns ErrConflict unless the budget is active.
	Close(ctx context.Context, userID, budgetID string, at time.Time) error
	ReplaceAllocations(context.Context, string, string, []BudgetAllocation, time.Time) (BudgetPeriod, error)
	List(context.Context, string) ([]BudgetPeriod, error)
}

// BillRepository returns bills with their paid due dates and pauses loaded.
type BillRepository interface {
	Create(context.Context, RecurringBill) (RecurringBill, error)
	Get(context.Context, string, string) (RecurringBill, error)
	List(context.Context, string, bool) ([]RecurringBill, error)
	// SetActive stops a bill or starts it again and records the pause; today is
	// the user's calendar day. It reports false when nothing changed.
	SetActive(ctx context.Context, userID, billID string, active bool, today, at time.Time) (bool, error)
	// MoveToAccount lets another account pay every bill of from, stopped ones too.
	MoveToAccount(ctx context.Context, userID, from, to string, at time.Time) error
	// AddOccurrence returns ErrConflict when the due date is already paid.
	AddOccurrence(context.Context, BillOccurrence) (BillOccurrence, error)
	// GetOccurrenceByTransactionID also finds a voided occurrence.
	GetOccurrenceByTransactionID(context.Context, string, string) (BillOccurrence, error)
}

type GoalRepository interface {
	Create(context.Context, SavingGoal) (SavingGoal, error)
	Get(context.Context, string, string) (SavingGoal, error)
	List(context.Context, string, bool) ([]SavingGoal, error)
	Update(context.Context, SavingGoal) (SavingGoal, error)
	AddContribution(context.Context, GoalContribution) (GoalContribution, error)
	GetContributionByTransactionID(context.Context, string, string) (GoalContribution, error)
	// Contributions whose transaction was reversed count in none of these.

	ContributedTotal(ctx context.Context, userID, goalID string) (Money, error)
	// SpendableByGoal totals what each goal received from spendable accounts,
	// also ones archived by now, since an instant.
	SpendableByGoal(ctx context.Context, userID string, since time.Time) (map[string]Money, error)
	// ContributedByGoal totals what each goal received from start up to but not
	// including end.
	ContributedByGoal(ctx context.Context, userID string, start, end time.Time) (map[string]Money, error)
}

type AuditRepository interface {
	Append(context.Context, AuditEvent) error
}

type AuditEvent struct {
	ID         string
	ActorType  string
	ActorID    string
	Action     string
	TargetType string
	TargetID   string
	RequestID  string
	Reason     string
	Metadata   map[string]string
	OccurredAt time.Time
}
