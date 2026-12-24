package domain

import (
	"context"
	"time"
)

type UserRepository interface {
	Create(context.Context, User) (User, error)
	GetByID(context.Context, string) (User, error)
	GetByEmail(context.Context, string) (User, error)
	UpdateProfile(context.Context, User) (User, error)
	// RequestDeletion returns ErrConflict unless the user is active.
	RequestDeletion(ctx context.Context, userID string, at time.Time) error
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
	List(context.Context, string, bool) ([]FinancialAccount, error)
	Update(context.Context, FinancialAccount) (FinancialAccount, error)
	Archive(context.Context, string, string, time.Time) error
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
	CashFlowTrend(context.Context, string, time.Time, time.Time, string) ([]TrendPoint, error)
}

type BudgetRepository interface {
	Create(context.Context, BudgetPeriod) (BudgetPeriod, error)
	Get(context.Context, string, string) (BudgetPeriod, error)
	// GetForUpdate locks the budget until the surrounding unit of work ends.
	GetForUpdate(context.Context, string, string) (BudgetPeriod, error)
	SetAllocation(context.Context, string, BudgetAllocation, time.Time) (BudgetPeriod, error)
	GetActive(context.Context, string, time.Time) (BudgetPeriod, error)
	Activate(context.Context, string, string, time.Time) (BudgetPeriod, error)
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
	// Contributions whose transaction was reversed count in none of the totals
	// below. Periods run from start up to but not including end.

	ContributedTotal(ctx context.Context, userID, goalID string) (Money, error)
	// ContributedBetween is the total over all of the user's goals.
	ContributedBetween(ctx context.Context, userID string, start, end time.Time) (Money, error)
	// RemainingCommitment sums, over active goals, what is left of the monthly
	// commitment given the contributions in the period. A goal never needs more
	// than what is missing from its target, nor less than zero.
	RemainingCommitment(ctx context.Context, userID string, start, end time.Time) (Money, error)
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
