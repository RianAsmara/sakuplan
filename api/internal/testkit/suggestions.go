package testkit

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/sakuplan/api/internal/domain"
)

type Suggestions struct {
	mu           sync.Mutex
	ByID         map[string]domain.BudgetSuggestion
	AICalls      map[string]int
	Transactions *Transactions
	Budgets      *Budgets
}

func NewSuggestions(t *Transactions, b *Budgets) *Suggestions {
	return &Suggestions{ByID: map[string]domain.BudgetSuggestion{}, AICalls: map[string]int{}, Transactions: t, Budgets: b}
}
func (r *Suggestions) FirstUnbilledExpenseAt(_ context.Context, u string) (time.Time, error) {
	var first time.Time
	for _, t := range r.Transactions.ByID {
		if t.UserID == u && t.Type == domain.TransactionExpense && t.ReversedByID == "" && !r.Transactions.paysBill(t.ID) && (first.IsZero() || t.OccurredAt.Before(first)) {
			first = t.OccurredAt
		}
	}
	if first.IsZero() {
		return first, domain.ErrNotFound
	}
	return first, nil
}
func (r *Suggestions) LockActiveBudget(ctx context.Context, u, id string) error {
	b, err := r.Budgets.Get(ctx, u, id)
	if err == nil && b.Status != domain.BudgetActive {
		return domain.ErrNotFound
	}
	return err
}
func (r *Suggestions) SyncPending(_ context.Context, u string, candidates []domain.BudgetSuggestion, at time.Time) ([]domain.BudgetSuggestion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []domain.BudgetSuggestion{}
	kept := map[string]bool{}
	for _, c := range candidates {
		c.UserID, c.Status, c.CreatedAt, c.UpdatedAt = strings.Clone(u), domain.SuggestionPending, at, at
		resolved := false
		for _, v := range r.ByID {
			if v.BudgetPeriodID != c.BudgetPeriodID || v.CategoryID != c.CategoryID || v.SuggestedAmount != c.SuggestedAmount {
				continue
			}
			resolved = v.Status == domain.SuggestionApplied || v.Status == domain.SuggestionDismissed
			c.ID, c.CreatedAt = v.ID, v.CreatedAt
			if v.ReasonCode == c.ReasonCode && v.AverageAmount == c.AverageAmount && v.CurrentAmount == c.CurrentAmount {
				c.AIExplanation, c.AIAttemptedAt = v.AIExplanation, v.AIAttemptedAt
			}
		}
		if resolved {
			continue
		}
		r.ByID[c.ID] = c
		kept[c.ID] = true
		out = append(out, c)
	}
	for id, v := range r.ByID {
		if v.UserID == u && v.Status == domain.SuggestionPending && !kept[id] {
			v.Status, v.UpdatedAt = domain.SuggestionSuperseded, at
			r.ByID[id] = v
		}
	}
	return out, nil
}
func (r *Suggestions) Get(_ context.Context, u, id string) (domain.BudgetSuggestion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.ByID[id]
	if !ok || v.UserID != u {
		return domain.BudgetSuggestion{}, domain.ErrNotFound
	}
	return v, nil
}
func (r *Suggestions) Resolve(_ context.Context, u, id string, status domain.SuggestionStatus, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.ByID[id]
	if !ok || v.UserID != u || v.Status != domain.SuggestionPending {
		return domain.ErrConflict
	}
	v.Status, v.UpdatedAt = status, at
	r.ByID[v.ID] = v
	return nil
}
func (r *Suggestions) ClaimExplanation(_ context.Context, u, id string, retryBefore, at time.Time) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.ByID[id]
	if !ok || v.UserID != u || v.Status != domain.SuggestionPending || v.AIExplanation != "" || (v.AIAttemptedAt != nil && !v.AIAttemptedAt.Before(retryBefore)) {
		return false, nil
	}
	v.AIAttemptedAt = &at
	r.ByID[v.ID] = v
	return true, nil
}
func (r *Suggestions) SaveExplanation(_ context.Context, s domain.BudgetSuggestion, text string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.ByID[s.ID]
	if ok && v.UserID == s.UserID && v.ReasonCode == s.ReasonCode && v.AverageAmount == s.AverageAmount && v.CurrentAmount == s.CurrentAmount {
		v.AIExplanation = text
		r.ByID[v.ID] = v
	}
	return nil
}
func (r *Suggestions) ReserveAICall(_ context.Context, u string, day time.Time, limit int) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := u + ":" + day.Format("2006-01-02")
	if r.AICalls[key] >= limit {
		return false, nil
	}
	r.AICalls[key]++
	return true, nil
}
