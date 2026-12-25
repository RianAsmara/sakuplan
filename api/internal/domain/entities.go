package domain

import (
	"slices"
	"time"
)

type UserStatus string

type UserRole string

const (
	UserStatusActive          UserStatus = "active"
	UserStatusSuspended       UserStatus = "suspended"
	UserStatusDeletionPending UserStatus = "deletion_pending"
	UserStatusDeleted         UserStatus = "deleted"

	RoleUser       UserRole = "user"
	RoleSuperAdmin UserRole = "super_admin"
	RoleOperations UserRole = "operations_admin"
	RoleSupport    UserRole = "support_agent"
	RoleAuditor    UserRole = "auditor"
)

type OnboardingStatus string

const (
	OnboardingPending OnboardingStatus = "pending"
	OnboardingSkipped OnboardingStatus = "skipped"
	// OnboardingIncomplete is a plan stored without a budget: an answer is missing.
	OnboardingIncomplete OnboardingStatus = "incomplete"
	OnboardingCompleted  OnboardingStatus = "completed"
)

type User struct {
	ID          string
	Email       string
	DisplayName string
	// PasswordHash is empty for a user who registered with Google.
	PasswordHash string
	// GoogleSubject is the id of the linked Google account, or empty.
	GoogleSubject string
	Status        UserStatus
	Role          UserRole
	Currency      string
	Timezone      string
	Payday        int
	MinimumBuffer Money
	// BufferReleasedOn is the calendar date the buffer was released, or nil. The
	// release ends with the next payday after it.
	BufferReleasedOn *time.Time
	AIConsent        bool

	AcceptedTermsVersion   string
	AcceptedPrivacyVersion string

	// AIConsentVersion and AIConsentAt record what was agreed to and when.
	// Both are empty while AIConsent is off.
	AIConsentVersion string
	AIConsentAt      *time.Time

	Onboarding OnboardingState

	CreatedAt time.Time
	UpdatedAt time.Time
}

// OnboardingState holds the request that completed the onboarding, so that a
// retry can be told from a second one.
type OnboardingState struct {
	Status      OnboardingStatus
	Key         string
	RequestHash string
}

type RefreshSession struct {
	ID           string
	UserID       string
	FamilyID     string
	TokenHash    string
	ReplacedByID string
	ExpiresAt    time.Time
	RevokedAt    *time.Time
	CreatedAt    time.Time
	UserAgent    string
	IPAddress    string
}

// Session is a refresh-token family as shown to its owner. ID is the family ID,
// which stays the same across token rotation.
type Session struct {
	ID           string
	UserAgent    string
	LastActiveAt time.Time
	CreatedAt    time.Time
	Current      bool
}

type AccountType string

const (
	AccountCash    AccountType = "cash"
	AccountBank    AccountType = "bank"
	AccountEWallet AccountType = "ewallet"
	AccountSavings AccountType = "savings"
	AccountOther   AccountType = "other"
)

type FinancialAccount struct {
	ID             string
	UserID         string
	Name           string
	Type           AccountType
	Currency       string
	InitialBalance Money
	Spendable      bool
	ArchivedAt     *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type CategoryKind string

const (
	CategoryIncome  CategoryKind = "income"
	CategoryExpense CategoryKind = "expense"
)

type Category struct {
	ID         string
	UserID     string
	Name       string
	Kind       CategoryKind
	Icon       string
	IsDefault  bool
	ArchivedAt *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type TransactionType string

type EntryDirection string

const (
	TransactionIncome     TransactionType = "income"
	TransactionExpense    TransactionType = "expense"
	TransactionTransfer   TransactionType = "transfer"
	TransactionAdjustment TransactionType = "adjustment"
	TransactionReversal   TransactionType = "reversal"

	EntryCredit EntryDirection = "credit"
	EntryDebit  EntryDirection = "debit"
)

type Transaction struct {
	ID                   string
	UserID               string
	Type                 TransactionType
	CategoryID           string
	Amount               Money
	OccurredAt           time.Time
	Note                 string
	Reason               string
	ReversesID           string
	ReversedByID         string
	IdempotencyKey       string
	IdempotencyOperation string
	RequestHash          string
	CreatedAt            time.Time
	Entries              []TransactionEntry
}

type TransactionEntry struct {
	ID            string
	TransactionID string
	AccountID     string
	Direction     EntryDirection
	Amount        Money
}

type BudgetStatus string

type BudgetSource string

const (
	BudgetDraft  BudgetStatus = "draft"
	BudgetActive BudgetStatus = "active"
	BudgetClosed BudgetStatus = "closed"

	BudgetManual     BudgetSource = "manual"
	BudgetRuleBased  BudgetSource = "rule_based"
	BudgetAIAssisted BudgetSource = "ai_assisted"
)

type BudgetPeriod struct {
	ID                string
	UserID            string
	StartDate         time.Time
	EndDate           time.Time
	ExpectedIncome    Money
	SavingsCommitment Money
	MinimumBuffer     Money
	Status            BudgetStatus
	Source            BudgetSource
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Allocations       []BudgetAllocation
}

type BudgetAllocation struct {
	ID             string
	BudgetPeriodID string
	CategoryID     string
	Amount         Money
}

type BillFrequency string

const (
	BillWeekly  BillFrequency = "weekly"
	BillMonthly BillFrequency = "monthly"
	BillYearly  BillFrequency = "yearly"
)

type RecurringBill struct {
	ID           string
	UserID       string
	Name         string
	Amount       Money
	DueDay       int
	Frequency    BillFrequency
	CategoryID   string
	AccountID    string
	ReminderDays int
	Active       bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
	// PaidDueDates holds the due dates paid and not reversed, oldest first.
	PaidDueDates []time.Time
	// FirstDueDate is zero when the first due date follows from CreatedAt.
	FirstDueDate time.Time
	// Pauses holds the finished periods in which the bill was stopped.
	Pauses []BillPause
}

// BillPause is a period between stopping a bill and starting it again, as
// calendar days of the user.
type BillPause struct {
	StoppedOn time.Time
	ResumedOn time.Time
}

// LastPaidDueDate is the latest paid due date, or nil if none is paid. It says
// nothing about earlier ones: a later month can be paid first.
func (b RecurringBill) LastPaidDueDate() *time.Time {
	if len(b.PaidDueDates) == 0 {
		return nil
	}
	last := slices.MaxFunc(b.PaidDueDates, time.Time.Compare)
	return &last
}

// BillOccurrence is the record of one due date being paid. An occurrence that
// is not voided IS the "paid" state; at most one exists per bill and due date.
// Reversing the payment voids it, and the due date can then be paid again.
type BillOccurrence struct {
	ID            string
	BillID        string
	UserID        string
	DueDate       time.Time
	Amount        Money
	TransactionID string
	CreatedAt     time.Time
	VoidedAt      *time.Time
}

type GoalStatus string

const (
	GoalActive    GoalStatus = "active"
	GoalCompleted GoalStatus = "completed"
	GoalArchived  GoalStatus = "archived"
)

type SavingGoal struct {
	ID           string
	UserID       string
	Name         string
	TargetAmount Money
	TargetDate   time.Time
	// MonthlyCommitment is what the goal asks for every payday cycle, from the
	// calendar date CommitmentStartsOn on.
	MonthlyCommitment  Money
	CommitmentStartsOn time.Time
	Priority           int
	Status             GoalStatus
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type GoalContribution struct {
	ID            string
	GoalID        string
	UserID        string
	AccountID     string
	Amount        Money
	OccurredAt    time.Time
	TransactionID string
	CreatedAt     time.Time
}

type RecommendationMode string

const (
	RecommendationConservative RecommendationMode = "conservative"
	RecommendationBalanced     RecommendationMode = "balanced"
	RecommendationFlexible     RecommendationMode = "flexible"
)

type RecommendationInput struct {
	ExpectedIncome    Money
	FixedBills        Money
	DebtPayments      Money
	RequestedSavings  Money
	MinimumBuffer     Money
	Dependants        int
	Mode              RecommendationMode
	CategoryWeights   map[string]int
	LockedAllocations map[string]Money
}

type Recommendation struct {
	Mode              RecommendationMode
	FixedBills        Money
	SavingsCommitment Money
	MinimumBuffer     Money
	Allocations       map[string]Money
	Unallocated       Money
	Warnings          []string
	ReasonCodes       []string
}

type SafeToSpend struct {
	LiquidBalance              Money
	UpcomingBills              Money
	RemainingSavingsCommitment Money
	MinimumBuffer              Money
	UntilPayday                Money
	Daily                      Money
	DaysRemaining              int
	RiskLevel                  string
	BufferReleased             bool
	// AwaitingIncome tells that no income came in around or since the last payday.
	AwaitingIncome bool
}
