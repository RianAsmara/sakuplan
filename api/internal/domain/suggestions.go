package domain

import (
	"context"
	"time"
)

type SuggestionKind string

type SuggestionReason string

type SuggestionStatus string

type ExplanationSource string

const (
	SuggestionNew    SuggestionKind = "new"
	SuggestionUpdate SuggestionKind = "update"

	ReasonSpendingAbove   SuggestionReason = "SPENDING_ABOVE_ALLOCATION"
	ReasonSpendingWithout SuggestionReason = "SPENDING_WITHOUT_ALLOCATION"
	ReasonSpendingBelow   SuggestionReason = "SPENDING_BELOW_ALLOCATION"

	SuggestionPending    SuggestionStatus = "pending"
	SuggestionApplied    SuggestionStatus = "applied"
	SuggestionDismissed  SuggestionStatus = "dismissed"
	SuggestionSuperseded SuggestionStatus = "superseded"

	ExplanationTemplate ExplanationSource = "template"
	ExplanationAI       ExplanationSource = "ai"

	// AIConsentVersion names the wording the user agrees to when turning AI
	// explanations on. Changing it makes earlier consent insufficient.
	AIConsentVersion = "2026-12-23"
)

type BudgetSuggestion struct {
	ID              string
	UserID          string
	BudgetPeriodID  string
	CategoryID      string
	Kind            SuggestionKind
	ReasonCode      SuggestionReason
	AverageAmount   Money
	CurrentAmount   Money
	SuggestedAmount Money
	Status          SuggestionStatus
	// AIExplanation caches the AI-written text; empty means use the template.
	AIExplanation string
	AIAttemptedAt *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type SuggestionRepository interface {
	// FirstUnbilledExpenseAt is the time of the first expense that did not pay a
	// registered bill, or ErrNotFound.
	FirstUnbilledExpenseAt(ctx context.Context, userID string) (time.Time, error)
	// LockActiveBudget serializes changes to one budget. It must run in a transaction.
	LockActiveBudget(ctx context.Context, userID, budgetID string) error
	// SyncPending makes candidates the user's only pending suggestions and
	// returns the pending ones in the given order. Candidates already applied
	// or dismissed are left out. The cached explanation survives only while the
	// facts it describes are unchanged.
	SyncPending(ctx context.Context, userID string, candidates []BudgetSuggestion, at time.Time) ([]BudgetSuggestion, error)
	Get(ctx context.Context, userID, id string) (BudgetSuggestion, error)
	// Resolve moves a pending suggestion to status, or returns ErrConflict.
	Resolve(ctx context.Context, userID, id string, status SuggestionStatus, at time.Time) error
	// ClaimExplanation reports whether the caller may ask the provider now:
	// only one caller wins, and only when the last attempt is before retryBefore.
	ClaimExplanation(ctx context.Context, userID, id string, retryBefore, at time.Time) (bool, error)
	// SaveExplanation stores text unless the suggestion's facts changed since s was read.
	SaveExplanation(ctx context.Context, s BudgetSuggestion, text string) error
	// ReserveAICall counts one call for day, or reports false at the limit.
	ReserveAICall(ctx context.Context, userID string, day time.Time, limit int) (bool, error)
}
