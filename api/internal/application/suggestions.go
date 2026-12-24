package application

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

const (
	suggestionHistoryMonths = 3
	suggestionRounding      = domain.Money(10_000)

	aiCallsPerDay       = 20
	aiConcurrency       = 4
	aiRetryAfter        = time.Hour
	maxExplanationRunes = 300
	customCategoryLabel = "kategori khusus"
)

// ExplanationLimits bounds how long one listing waits for the AI provider.
// Total covers all calls together; no call starts after StartWithin, so a
// doomed call does not use up quota.
type ExplanationLimits struct {
	Total       time.Duration
	StartWithin time.Duration
}

func DefaultExplanationLimits() ExplanationLimits {
	return ExplanationLimits{Total: 5 * time.Second, StartWithin: 3 * time.Second}
}

type allocationSetter interface {
	SetAllocation(ctx context.Context, userID, budgetID, categoryID string, amount domain.Money) (domain.BudgetPeriod, error)
}

type SuggestionService struct {
	repo         domain.SuggestionRepository
	users        domain.UserRepository
	budgets      domain.BudgetRepository
	bills        domain.BillRepository
	categories   domain.CategoryRepository
	transactions domain.TransactionRepository
	allocations  allocationSetter
	explainer    ports.SuggestionExplainer
	limits       ExplanationLimits
	uow          ports.UnitOfWork
	clock        ports.Clock
	ids          ports.IDGenerator
}

// NewSuggestionService accepts a nil explainer, which means templates only.
func NewSuggestionService(repo domain.SuggestionRepository, users domain.UserRepository, budgets domain.BudgetRepository, bills domain.BillRepository, categories domain.CategoryRepository, transactions domain.TransactionRepository, allocations allocationSetter, explainer ports.SuggestionExplainer, limits ExplanationLimits, uow ports.UnitOfWork, clock ports.Clock, ids ports.IDGenerator) *SuggestionService {
	return &SuggestionService{repo: repo, users: users, budgets: budgets, bills: bills, categories: categories, transactions: transactions, allocations: allocations, explainer: explainer, limits: limits, uow: uow, clock: clock, ids: ids}
}

type ExplainedSuggestion struct {
	domain.BudgetSuggestion
	CategoryName string
	Explanation  string
	Source       domain.ExplanationSource
}

// List regenerates the pending suggestions of the active budget and explains
// them. The database transaction ends before any AI call starts.
func (s *SuggestionService) List(ctx context.Context, userID string) ([]ExplainedSuggestion, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	local, err := inUserTimezone(user, now)
	if err != nil {
		return nil, err
	}
	byID, err := s.expenseCategories(ctx, userID)
	if err != nil {
		return nil, err
	}

	var pending []domain.BudgetSuggestion
	err = s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		budget, txErr := s.lockActiveBudget(txctx, userID, domain.CalendarDate(local))
		if errors.Is(txErr, domain.ErrNotFound) {
			pending, txErr = s.repo.SyncPending(txctx, userID, nil, now)
			return txErr
		}
		if txErr != nil {
			return txErr
		}
		candidates, free, txErr := s.candidates(txctx, budget, local, byID)
		if txErr != nil {
			return txErr
		}
		for i := range candidates {
			candidates[i].ID = s.ids.New()
		}
		if pending, txErr = s.repo.SyncPending(txctx, userID, candidates, now); txErr != nil {
			return txErr
		}
		// Chosen after syncing, so a dismissed increase takes up no room.
		if fitting := fitTogether(pending, free); len(fitting) < len(pending) {
			pending, txErr = s.repo.SyncPending(txctx, userID, fitting, now)
		}
		return txErr
	})
	if err != nil {
		return nil, err
	}

	out := make([]ExplainedSuggestion, len(pending))
	for i, suggestion := range pending {
		name := byID[suggestion.CategoryID].Name
		out[i] = ExplainedSuggestion{BudgetSuggestion: suggestion, CategoryName: name, Explanation: explanationTemplate(suggestion, name), Source: domain.ExplanationTemplate}
		if suggestion.AIExplanation != "" && explanationIsGrounded(suggestion.AIExplanation, suggestion) {
			out[i].Explanation, out[i].Source = suggestion.AIExplanation, domain.ExplanationAI
		}
	}
	// Consent to an older wording does not cover the current one (AI-004).
	if s.explainer != nil && user.AIConsent && user.AIConsentVersion == domain.AIConsentVersion {
		if err := s.explainWithAI(ctx, out, byID, now); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// lockActiveBudget re-reads the budget after locking it, so a concurrent
// allocation change is either fully visible or waits.
func (s *SuggestionService) lockActiveBudget(ctx context.Context, userID string, today time.Time) (domain.BudgetPeriod, error) {
	budget, err := s.budgets.GetActive(ctx, userID, today)
	if err != nil {
		return domain.BudgetPeriod{}, err
	}
	if err := s.repo.LockActiveBudget(ctx, userID, budget.ID); err != nil {
		return domain.BudgetPeriod{}, err
	}
	return s.budgets.Get(ctx, userID, budget.ID)
}

func (s *SuggestionService) expenseCategories(ctx context.Context, userID string) (map[string]domain.Category, error) {
	categories, err := s.categories.List(ctx, userID, domain.CategoryExpense, false)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]domain.Category, len(categories))
	for _, category := range categories {
		byID[category.ID] = category
	}
	return byID, nil
}

// candidates runs the engine on the locked budget. free is what the income
// leaves after bills, savings, buffer and allocations; below zero there is a
// shortfall.
func (s *SuggestionService) candidates(ctx context.Context, budget domain.BudgetPeriod, local time.Time, categories map[string]domain.Category) (out []domain.BudgetSuggestion, free domain.Money, err error) {
	averages, err := s.monthlyAverages(ctx, budget.UserID, local)
	if err != nil {
		return nil, 0, err
	}
	bills, err := s.bills.List(ctx, budget.UserID, false)
	if err != nil {
		return nil, 0, err
	}
	shortfall, err := budgetShortfall(budget, bills, local.Location())
	if err != nil {
		return nil, 0, err
	}
	billed := make(map[string]bool, len(bills))
	for _, bill := range bills {
		billed[bill.CategoryID] = true
	}
	free = -shortfall.Shortfall
	return suggestAllocations(budget, averages, categories, billed, free), free, nil
}

// monthlyAverages is expense per category over the previous three complete
// calendar months, or fewer when the history is shorter. The month of the first
// expense is complete only if that expense was on its first day. Payments of
// registered bills are left out: those are reserved as bills. It is nil when
// there is no complete month.
func (s *SuggestionService) monthlyAverages(ctx context.Context, userID string, local time.Time) (map[string]domain.Money, error) {
	first, err := s.repo.FirstUnbilledExpenseAt(ctx, userID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	first = first.In(local.Location())
	months := (local.Year()-first.Year())*12 + int(local.Month()) - int(first.Month())
	if first.Day() > 1 {
		months--
	}
	months = min(months, suggestionHistoryMonths)
	if months < 1 {
		return nil, nil
	}
	thisMonth, _ := monthDates(local)
	start, end := datesIn(thisMonth.AddDate(0, -months, 0), thisMonth.AddDate(0, 0, -1), local.Location())
	spent, err := s.transactions.UnbilledSpentByCategory(ctx, userID, start, end)
	if err != nil {
		return nil, err
	}
	averages := make(map[string]domain.Money, len(spent)+1)
	for categoryID, total := range spent {
		// Round fractions up so any spending gives a positive average.
		averages[categoryID] = ceilDiv(total, domain.Money(months))
	}
	return averages, nil
}

func ceilDiv(value, divisor domain.Money) domain.Money {
	quotient := value / divisor
	if value%divisor != 0 {
		quotient++
	}
	return quotient
}

// suggestAllocations is the deterministic engine. A nil averages map means no
// complete month of history and gives no suggestions. Increases come first, then
// reductions, each with the largest change first. Every increase fits in free by
// itself. Categories with a bill are never reduced: their allocation may be
// meant for the bill, whose payments are not part of the averages.
func suggestAllocations(budget domain.BudgetPeriod, averages map[string]domain.Money, categories map[string]domain.Category, billed map[string]bool, free domain.Money) []domain.BudgetSuggestion {
	if averages == nil {
		return nil
	}
	allocated := make(map[string]domain.Money, len(budget.Allocations))
	for _, allocation := range budget.Allocations {
		allocated[allocation.CategoryID] = allocation.Amount
	}
	var increases, reductions []domain.BudgetSuggestion
	for categoryID := range categories {
		average := averages[categoryID]
		current, exists := allocated[categoryID]
		v := domain.BudgetSuggestion{
			UserID: budget.UserID, BudgetPeriodID: budget.ID, CategoryID: categoryID, Kind: domain.SuggestionUpdate, Status: domain.SuggestionPending,
			AverageAmount: average, CurrentAmount: current, SuggestedAmount: ceilDiv(average, suggestionRounding) * suggestionRounding,
		}
		switch {
		case !exists && average > 0:
			v.Kind, v.ReasonCode = domain.SuggestionNew, domain.ReasonSpendingWithout
		case exists && average-current > current/10:
			v.ReasonCode = domain.ReasonSpendingAbove
		// Rounding up can pass a small allocation; that would not be a reduction.
		case exists && !billed[categoryID] && average < current-average && v.SuggestedAmount < current:
			v.ReasonCode = domain.ReasonSpendingBelow
			reductions = append(reductions, v)
			continue
		default:
			continue
		}
		if v.SuggestedAmount-current <= free {
			increases = append(increases, v)
		}
	}
	largestChangeFirst := func(a, b domain.BudgetSuggestion) int {
		changeA, changeB := a.SuggestedAmount-a.CurrentAmount, b.SuggestedAmount-b.CurrentAmount
		return cmp.Or(cmp.Compare(max(changeB, -changeB), max(changeA, -changeA)), strings.Compare(a.CategoryID, b.CategoryID))
	}
	slices.SortFunc(increases, largestChangeFirst)
	slices.SortFunc(reductions, largestChangeFirst)
	return append(increases, reductions...)
}

// fitTogether keeps the increases that fit in free together, in order, and every
// reduction. Reductions make no room: the user may not apply them.
func fitTogether(items []domain.BudgetSuggestion, free domain.Money) []domain.BudgetSuggestion {
	out := make([]domain.BudgetSuggestion, 0, len(items))
	for _, v := range items {
		change := v.SuggestedAmount - v.CurrentAmount
		if change > max(free, 0) {
			continue
		}
		free -= max(change, 0)
		out = append(out, v)
	}
	return out
}

func explanationTemplate(v domain.BudgetSuggestion, category string) string {
	average, current, suggested := formatRupiah(v.AverageAmount), formatRupiah(v.CurrentAmount), formatRupiah(v.SuggestedAmount)
	switch v.ReasonCode {
	case domain.ReasonSpendingAbove:
		return fmt.Sprintf("Rata-rata pengeluaran %s %s per bulan, sedangkan alokasinya %s. Bisa dipertimbangkan alokasi %s agar lebih sesuai kebiasaanmu.", category, average, current, suggested)
	case domain.ReasonSpendingWithout:
		return fmt.Sprintf("Rata-rata pengeluaran %s %s per bulan, dan belum ada alokasinya. Bisa dipertimbangkan alokasi %s agar pengeluaran ini ikut terpantau.", category, average, suggested)
	default:
		return fmt.Sprintf("Rata-rata pengeluaran %s %s per bulan, sedangkan alokasinya %s. Bisa dipertimbangkan alokasi %s, sehingga sisanya tersedia untuk kebutuhan lain.", category, average, current, suggested)
	}
}

// explainWithAI replaces templates with AI text where it can. Provider failures
// keep the template; only database errors are returned.
func (s *SuggestionService) explainWithAI(ctx context.Context, items []ExplainedSuggestion, categories map[string]domain.Category, now time.Time) error {
	callCtx, cancelCalls := context.WithTimeout(ctx, s.limits.Total)
	defer cancelCalls()
	startCtx, cancelStart := context.WithTimeout(ctx, s.limits.StartWithin)
	defer cancelStart()

	slots := make(chan struct{}, aiConcurrency)
	failures := make([]error, len(items))
	var wg sync.WaitGroup
	for i := range items {
		if items[i].Source == domain.ExplanationAI {
			continue
		}
		wg.Go(func() {
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			case <-startCtx.Done():
				return
			}
			if startCtx.Err() != nil {
				return
			}
			text, err := s.aiExplanation(ctx, callCtx, items[i].BudgetSuggestion, categories[items[i].CategoryID], now)
			if err != nil {
				failures[i] = err
			} else if text != "" {
				items[i].Explanation, items[i].Source = text, domain.ExplanationAI
			}
		})
	}
	wg.Wait()
	return errors.Join(failures...)
}

// aiExplanation returns "" when the template should be used. Claiming first
// stops concurrent listings from paying for the same explanation twice.
func (s *SuggestionService) aiExplanation(ctx, callCtx context.Context, v domain.BudgetSuggestion, category domain.Category, now time.Time) (string, error) {
	claimed, err := s.repo.ClaimExplanation(ctx, v.UserID, v.ID, now.Add(-aiRetryAfter), now)
	if err != nil || !claimed {
		return "", err
	}
	// The quota day is UTC: changing the profile timezone must not reset it.
	reserved, err := s.repo.ReserveAICall(ctx, v.UserID, domain.CalendarDate(now.UTC()), aiCallsPerDay)
	if err != nil || !reserved {
		return "", err
	}
	name := category.Name
	if !category.IsDefault {
		name = customCategoryLabel // user-written text never leaves the system
	}
	raw, callErr := s.explainer.Explain(callCtx, ports.SuggestionFacts{ReasonCode: v.ReasonCode, CategoryName: name, AverageAmount: v.AverageAmount, CurrentAmount: v.CurrentAmount, SuggestedAmount: v.SuggestedAmount})
	text := ""
	if callErr == nil {
		text = sanitizeExplanation(raw)
	}
	if text == "" || !explanationIsGrounded(text, v) {
		return "", nil
	}
	return text, s.repo.SaveExplanation(ctx, v, text)
}

// sanitizeExplanation turns provider output into one line of plain text:
// control and invisible formatting characters are removed, whitespace is
// collapsed, and the length is capped in runes.
func sanitizeExplanation(raw string) string {
	cleaned := strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case r == unicode.ReplacementChar, unicode.IsControl(r), unicode.Is(unicode.Cf, r):
			return -1
		}
		return r
	}, raw)
	text := strings.Join(strings.Fields(cleaned), " ")
	if runes := []rune(text); len(runes) > maxExplanationRunes {
		text = strings.TrimSpace(string(runes[:maxExplanationRunes]))
	}
	return text
}

// Apply sets the suggested allocation and resolves the suggestion atomically. It
// returns ErrConflict when the engine would no longer suggest the same change:
// spending, bills or the budget changed, and the increase may not fit anymore.
// SetAllocation locks the budget first and Resolve touches the suggestion
// second, the same order List uses, so the two cannot deadlock.
func (s *SuggestionService) Apply(ctx context.Context, userID, id string) (domain.BudgetPeriod, error) {
	// Unlocked, to answer for a suggestion that is not the user's.
	if _, err := s.repo.Get(ctx, userID, id); err != nil {
		return domain.BudgetPeriod{}, err
	}
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return domain.BudgetPeriod{}, err
	}
	local, err := inUserTimezone(user, s.clock.Now())
	if err != nil {
		return domain.BudgetPeriod{}, err
	}
	categories, err := s.expenseCategories(ctx, userID)
	if err != nil {
		return domain.BudgetPeriod{}, err
	}
	var budget domain.BudgetPeriod
	err = s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		active, txErr := s.lockActiveBudget(txctx, userID, domain.CalendarDate(local))
		if errors.Is(txErr, domain.ErrNotFound) {
			return domain.ErrConflict // the budget ended
		}
		if txErr != nil {
			return txErr
		}
		suggestion, txErr := s.repo.Get(txctx, userID, id)
		if txErr != nil {
			return txErr
		}
		if suggestion.Status != domain.SuggestionPending {
			return domain.ErrConflict
		}
		current, _, txErr := s.candidates(txctx, active, local, categories)
		if txErr != nil {
			return txErr
		}
		if !slices.ContainsFunc(current, func(v domain.BudgetSuggestion) bool {
			return v.BudgetPeriodID == suggestion.BudgetPeriodID && v.CategoryID == suggestion.CategoryID && v.CurrentAmount == suggestion.CurrentAmount && v.SuggestedAmount == suggestion.SuggestedAmount
		}) {
			return domain.ErrConflict
		}
		budget, txErr = s.allocations.SetAllocation(txctx, userID, suggestion.BudgetPeriodID, suggestion.CategoryID, suggestion.SuggestedAmount)
		if txErr != nil {
			return txErr
		}
		return s.repo.Resolve(txctx, userID, id, domain.SuggestionApplied, s.clock.Now())
	})
	if err != nil {
		return domain.BudgetPeriod{}, err
	}
	return budget, nil
}

func (s *SuggestionService) Dismiss(ctx context.Context, userID, id string) error {
	if _, err := s.repo.Get(ctx, userID, id); err != nil {
		return err
	}
	return s.repo.Resolve(ctx, userID, id, domain.SuggestionDismissed, s.clock.Now())
}
