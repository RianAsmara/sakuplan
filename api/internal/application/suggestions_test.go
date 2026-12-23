package application_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
	"github.com/sakuplan/api/internal/testkit"
)

type fakeExplainer struct {
	mu    sync.Mutex
	calls []ports.SuggestionFacts
	text  string
	err   error
	block bool
}

func (e *fakeExplainer) Explain(ctx context.Context, facts ports.SuggestionFacts) (string, error) {
	e.mu.Lock()
	e.calls = append(e.calls, facts)
	e.mu.Unlock()
	if e.block {
		<-ctx.Done()
		return "", ctx.Err()
	}
	return e.text, e.err
}

// setAllocation is a stand-in for BudgetService.SetAllocation.
type setAllocation struct {
	budgets *testkit.Budgets
	err     error
}

func (a setAllocation) SetAllocation(_ context.Context, _, budgetID, categoryID string, amount domain.Money) (domain.BudgetPeriod, error) {
	if a.err != nil {
		return domain.BudgetPeriod{}, a.err
	}
	budget := a.budgets.ByID[budgetID]
	budget.Allocations = slices.DeleteFunc(slices.Clone(budget.Allocations), func(v domain.BudgetAllocation) bool { return v.CategoryID == categoryID })
	budget.Allocations = append(budget.Allocations, domain.BudgetAllocation{CategoryID: categoryID, Amount: amount})
	a.budgets.ByID[budgetID] = budget
	return budget, nil
}

type suggestionFixture struct {
	repo       *testkit.Suggestions
	users      *testkit.Users
	budgets    *testkit.Budgets
	categories *testkit.Categories
	txs        *testkit.Transactions
	explainer  *fakeExplainer
	clock      *testkit.Clock
	ids        *testkit.IDs
	setter     setAllocation
	limits     application.ExplanationLimits
}

// newSuggestionFixture has an active October budget of 10.000.000 with nothing
// allocated; tests add allocations and spending in July to September.
func newSuggestionFixture() *suggestionFixture {
	f := &suggestionFixture{users: testkit.NewUsers(), budgets: testkit.NewBudgets(), categories: testkit.NewCategories(), explainer: &fakeExplainer{text: "Penjelasan AI."},
		clock: &testkit.Clock{Time: time.Date(2026, 10, 10, 3, 0, 0, 0, time.UTC)}, ids: &testkit.IDs{}, limits: application.DefaultExplanationLimits()}
	f.txs = testkit.NewTransactions(nil)
	f.repo = testkit.NewSuggestions(f.txs, f.budgets)
	f.setter = setAllocation{budgets: f.budgets}
	f.users.ByID["u1"] = domain.User{ID: "u1", Status: domain.UserStatusActive, Timezone: "Asia/Jakarta"}
	f.budgets.ByID["bp"] = domain.BudgetPeriod{ID: "bp", UserID: "u1", Status: domain.BudgetActive, ExpectedIncome: 10_000_000, StartDate: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC)}
	return f
}

func (f *suggestionFixture) service() *application.SuggestionService {
	return application.NewSuggestionService(f.repo, f.users, f.budgets, f.categories, f.txs, f.setter, f.explainer, f.limits, testkit.UOW{}, f.clock, f.ids)
}

func (f *suggestionFixture) category(id string, isDefault bool) {
	owner := "u1"
	if isDefault {
		owner = ""
	}
	f.categories.ByID[id] = domain.Category{ID: id, UserID: owner, Name: "Nama " + id, Kind: domain.CategoryExpense, IsDefault: isDefault}
}

func (f *suggestionFixture) allocate(categoryID string, amount domain.Money) {
	_, _ = f.setter.SetAllocation(context.Background(), "u1", "bp", categoryID, amount)
}

func (f *suggestionFixture) spend(categoryID string, amount domain.Money, at time.Time) {
	id := fmt.Sprintf("t%d", len(f.txs.ByID))
	f.txs.ByID[id] = domain.Transaction{ID: id, UserID: "u1", Type: domain.TransactionExpense, CategoryID: categoryID, Amount: amount, OccurredAt: at}
}

func (f *suggestionFixture) consent() {
	user := f.users.ByID["u1"]
	user.AIConsent, user.AIConsentVersion = true, domain.AIConsentVersion
	f.users.ByID["u1"] = user
}

func (f *suggestionFixture) list(t *testing.T) []application.ExplainedSuggestion {
	t.Helper()
	items, err := f.service().List(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	return items
}

func july(day int) time.Time { return time.Date(2026, 7, day, 12, 0, 0, 0, jakarta) }

func TestSuggestionRules(t *testing.T) {
	cases := []struct {
		name      string
		allocated domain.Money // -1 means no allocation
		spent     domain.Money // over three months
		reason    domain.SuggestionReason
		suggested domain.Money
	}{
		{"exactly 10% above is ignored", 100_000, 330_000, "", 0},
		{"over 10% above", 100_000, 330_003, domain.ReasonSpendingAbove, 120_000},
		{"exact multiple of 10.000 stays", 100_000, 360_000, domain.ReasonSpendingAbove, 120_000},
		{"no allocation", -1, 3, domain.ReasonSpendingWithout, 10_000},
		{"no allocation and no spending", -1, 0, "", 0},
		{"exactly half is ignored", 100_000, 150_000, "", 0},
		{"below half", 100_000, 149_997, domain.ReasonSpendingBelow, 50_000},
		{"unused allocation", 100_000, 0, domain.ReasonSpendingBelow, 0},
		{"rounding must not turn a reduction into an increase", 8_000, 3_000, "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newSuggestionFixture()
			f.category("food", true)
			f.category("other", true)
			f.allocate("other", 1)
			f.spend("other", 3, july(1))
			if tc.allocated >= 0 {
				f.allocate("food", tc.allocated)
			}
			if tc.spent > 0 {
				f.spend("food", tc.spent, july(1))
			}
			items := f.list(t)
			if tc.reason == "" {
				if len(items) != 0 {
					t.Fatalf("expected no suggestion, got %+v", items)
				}
				return
			}
			if len(items) != 1 || items[0].ReasonCode != tc.reason || items[0].SuggestedAmount != tc.suggested {
				t.Fatalf("got %+v, want %s %d", items, tc.reason, tc.suggested)
			}
			wantKind := domain.SuggestionUpdate
			if tc.allocated < 0 {
				wantKind = domain.SuggestionNew
			}
			if items[0].Kind != wantKind || items[0].Source != domain.ExplanationTemplate || !strings.Contains(items[0].Explanation, "Nama food") {
				t.Fatalf("unexpected suggestion: %+v", items[0])
			}
		})
	}
}

func TestSuggestionHistoryWindow(t *testing.T) {
	cases := []struct {
		name  string
		dates []time.Time
		want  domain.Money
	}{
		{"three full months", []time.Time{july(1)}, 100_000},
		{"local month start, still June in UTC", []time.Time{time.Date(2026, 7, 1, 0, 30, 0, 0, jakarta)}, 100_000},
		{"two months since the first expense", []time.Time{time.Date(2026, 8, 20, 0, 0, 0, 0, jakarta)}, 150_000},
		{"older history keeps three months", []time.Time{time.Date(2025, 1, 1, 0, 0, 0, 0, jakarta), july(1)}, 100_000},
		{"current month is not a full month", []time.Time{time.Date(2026, 10, 1, 0, 30, 0, 0, jakarta)}, 0},
		{"no history", nil, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newSuggestionFixture()
			f.category("food", true)
			// An unused allocation must not be reduced without history.
			f.category("idle", true)
			if tc.want == 0 {
				f.allocate("idle", 500_000)
			}
			for _, at := range tc.dates {
				f.spend("food", 300_000, at)
			}
			items := f.list(t)
			if tc.want == 0 {
				if len(items) != 0 {
					t.Fatalf("expected none, got %+v", items)
				}
				return
			}
			if len(items) != 1 || items[0].SuggestedAmount != tc.want {
				t.Fatalf("got %+v, want %d", items, tc.want)
			}
		})
	}
}

func TestSuggestionsFitTheBudgetAndPutLargestIncreaseFirst(t *testing.T) {
	f := newSuggestionFixture()
	budget := f.budgets.ByID["bp"]
	budget.ExpectedIncome, budget.SavingsCommitment, budget.MinimumBuffer = 1_000_000, 200_000, 100_000
	f.budgets.ByID["bp"] = budget
	for id, spent := range map[string]domain.Money{"small": 300_000, "exact": 900_000, "tooBig": 930_000, "cut": 30_000} {
		f.category(id, true)
		f.spend(id, spent, july(2))
	}
	f.allocate("cut", 400_000) // leaves 300.000 free
	got := []string{}
	for _, item := range f.list(t) {
		got = append(got, item.CategoryID)
	}
	if want := []string{"exact", "small", "cut"}; !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestSuggestionLifecycle(t *testing.T) {
	f := newSuggestionFixture()
	f.category("food", true)
	f.category("fun", true)
	f.spend("food", 300_000, july(1))
	f.spend("fun", 600_000, july(1))
	svc, ctx := f.service(), context.Background()

	first := f.list(t)
	again := f.list(t)
	if len(first) != 2 || len(again) != 2 || first[0].ID != again[0].ID || len(f.repo.ByID) != 2 {
		t.Fatalf("expected stable suggestions, got %+v then %+v", first, again)
	}
	fun, food := first[0], first[1]

	if err := svc.Dismiss(ctx, "u2", fun.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected not found for another user, got %v", err)
	}
	if err := svc.Dismiss(ctx, "u1", fun.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Dismiss(ctx, "u1", fun.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected conflict on second dismiss, got %v", err)
	}
	if left := f.list(t); len(left) != 1 || left[0].ID != food.ID {
		t.Fatalf("dismissed suggestion came back: %+v", left)
	}

	if _, err := svc.Apply(ctx, "u2", food.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected not found for another user, got %v", err)
	}
	budget, err := svc.Apply(ctx, "u1", food.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(budget.Allocations) != 1 || budget.Allocations[0].Amount != 100_000 {
		t.Fatalf("allocation not applied: %+v", budget.Allocations)
	}
	if _, err := svc.Apply(ctx, "u1", food.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected conflict on second apply, got %v", err)
	}

	// New spending changes the amount: the old pending row is superseded.
	f.category("rent", true)
	f.spend("rent", 300_000, july(1))
	stale := f.list(t)[0]
	f.spend("rent", 300_000, july(1))
	fresh := f.list(t)
	if len(fresh) != 1 || fresh[0].ID == stale.ID || f.repo.ByID[stale.ID].Status != domain.SuggestionSuperseded {
		t.Fatalf("expected %s superseded, got %+v", stale.ID, fresh)
	}
	if _, err := svc.Apply(ctx, "u1", stale.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected conflict applying a superseded suggestion, got %v", err)
	}
}

func TestSuggestionApplyKeepsPendingWhenAllocationFails(t *testing.T) {
	f := newSuggestionFixture()
	f.category("food", true)
	f.spend("food", 300_000, july(1))
	item := f.list(t)[0]
	f.setter.err = domain.ErrBudgetOverallocated
	if _, err := f.service().Apply(context.Background(), "u1", item.ID); !errors.Is(err, domain.ErrBudgetOverallocated) {
		t.Fatalf("expected overallocated, got %v", err)
	}
	if f.repo.ByID[item.ID].Status != domain.SuggestionPending {
		t.Fatal("a failed apply must leave the suggestion pending")
	}
}

func TestSuggestionsEmptyWithoutActiveBudget(t *testing.T) {
	f := newSuggestionFixture()
	f.category("food", true)
	f.spend("food", 300_000, july(1))
	item := f.list(t)[0]
	f.clock.Time = time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC)
	if items := f.list(t); len(items) != 0 || f.repo.ByID[item.ID].Status != domain.SuggestionSuperseded {
		t.Fatalf("expected no suggestions and the old one superseded, got %+v", items)
	}
}

func TestAIExplanationSendsMinimalFactsAndIsCached(t *testing.T) {
	f := newSuggestionFixture()
	f.consent()
	f.category("food", true)
	f.category("secret", false)
	f.spend("food", 300_000, july(1))
	f.spend("secret", 600_000, july(1))
	for range 2 {
		for _, item := range f.list(t) {
			if item.Source != domain.ExplanationAI || item.Explanation != "Penjelasan AI." {
				t.Fatalf("expected AI text, got %+v", item)
			}
		}
	}
	if len(f.explainer.calls) != 2 {
		t.Fatalf("expected one call per suggestion, got %d", len(f.explainer.calls))
	}
	for _, facts := range f.explainer.calls {
		want := ports.SuggestionFacts{ReasonCode: domain.ReasonSpendingWithout, CategoryName: "Nama food", AverageAmount: 100_000, SuggestedAmount: 100_000}
		if facts.AverageAmount == 200_000 {
			want = ports.SuggestionFacts{ReasonCode: domain.ReasonSpendingWithout, CategoryName: "kategori khusus", AverageAmount: 200_000, SuggestedAmount: 200_000}
		}
		if facts != want {
			t.Fatalf("sent %+v, want %+v", facts, want)
		}
	}
	// Same suggested amount, different facts: the cached text is outdated.
	f.spend("food", -30, july(1))
	f.list(t)
	if len(f.explainer.calls) != 3 {
		t.Fatalf("expected a new call after the facts changed, got %d", len(f.explainer.calls))
	}
}

func TestAIExplanationRequiresCurrentConsent(t *testing.T) {
	for name, set := range map[string]func(*domain.User){
		"off":             func(*domain.User) {},
		"without version": func(u *domain.User) { u.AIConsent = true },
		"older version":   func(u *domain.User) { u.AIConsent, u.AIConsentVersion = true, "2020-01-01" },
	} {
		t.Run(name, func(t *testing.T) {
			f := newSuggestionFixture()
			user := f.users.ByID["u1"]
			set(&user)
			f.users.ByID["u1"] = user
			f.category("food", true)
			f.spend("food", 300_000, july(1))
			if items := f.list(t); items[0].Source != domain.ExplanationTemplate || len(f.explainer.calls) != 0 {
				t.Fatalf("AI used without consent: %+v", items)
			}
		})
	}
}

func TestAIFailureUsesTemplateAndWaitsBeforeRetrying(t *testing.T) {
	f := newSuggestionFixture()
	f.consent()
	f.category("food", true)
	f.spend("food", 300_000, july(1))
	f.explainer.err = errors.New("provider down")
	for range 3 {
		if items := f.list(t); items[0].Source != domain.ExplanationTemplate || items[0].Explanation == "" {
			t.Fatalf("expected the template, got %+v", items)
		}
	}
	if len(f.explainer.calls) != 1 {
		t.Fatalf("expected no immediate retry, got %d calls", len(f.explainer.calls))
	}
	f.explainer.err = nil
	f.clock.Time = f.clock.Time.Add(time.Hour + time.Second)
	if items := f.list(t); items[0].Source != domain.ExplanationAI {
		t.Fatalf("expected a retry after an hour, got %+v", items)
	}
}

func TestAIQuotaPerDay(t *testing.T) {
	f := newSuggestionFixture()
	f.consent()
	for i := range 25 {
		id := fmt.Sprintf("c%02d", i)
		f.category(id, true)
		f.spend(id, 30_000, july(1))
	}
	countAI := func() int {
		count := 0
		for _, item := range f.list(t) {
			if item.Source == domain.ExplanationAI {
				count++
			}
		}
		return count
	}
	if got := countAI(); got != 20 || len(f.explainer.calls) != 20 {
		t.Fatalf("expected 20 AI explanations, got %d with %d calls", got, len(f.explainer.calls))
	}
	f.clock.Time = f.clock.Time.AddDate(0, 0, 1)
	if got := countAI(); got != 25 {
		t.Fatalf("expected the rest the next day, got %d", got)
	}
}

func TestAISlowProviderIsBoundedInTimeAndCalls(t *testing.T) {
	f := newSuggestionFixture()
	f.consent()
	f.explainer.block = true
	f.limits = application.ExplanationLimits{Total: 100 * time.Millisecond, StartWithin: 60 * time.Millisecond}
	for i := range 12 {
		id := fmt.Sprintf("c%02d", i)
		f.category(id, true)
		f.spend(id, 30_000, july(1))
	}
	started := time.Now()
	items := f.list(t)
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("took %s", elapsed)
	}
	if len(items) != 12 || len(f.explainer.calls) != 4 {
		t.Fatalf("expected 12 templates after 4 calls, got %d after %d", len(items), len(f.explainer.calls))
	}
}

func TestConcurrentListsShareOneExplanationCall(t *testing.T) {
	f := newSuggestionFixture()
	f.consent()
	f.category("food", true)
	f.spend("food", 300_000, july(1))
	svc := f.service()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if _, err := svc.List(context.Background(), "u1"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if len(f.explainer.calls) != 1 || len(f.repo.ByID) != 1 {
		t.Fatalf("expected one call and one row, got %d and %d", len(f.explainer.calls), len(f.repo.ByID))
	}
}

func TestAIOutputIsSanitized(t *testing.T) {
	cases := map[string]struct{ raw, want string }{
		"control and bidi characters": {"Naik\x00kan\u202e\n\n alokasi\t\x1b[31mini\u200b.", "Naikkan alokasi [31mini."},
		"invalid UTF-8":               {"a\xffb", "ab"},
		"capped on a rune boundary":   {strings.Repeat("é", 400), strings.Repeat("é", 300)},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := newSuggestionFixture()
			f.consent()
			f.explainer.text = tc.raw
			f.category("food", true)
			f.spend("food", 300_000, july(1))
			got := f.list(t)[0]
			if got.Explanation != tc.want || !utf8.ValidString(got.Explanation) {
				t.Fatalf("got %q, want %q", got.Explanation, tc.want)
			}
		})
	}
	f := newSuggestionFixture()
	f.consent()
	f.explainer.text = " \n\x00"
	f.category("food", true)
	f.spend("food", 300_000, july(1))
	if got := f.list(t)[0]; got.Source != domain.ExplanationTemplate {
		t.Fatalf("blank output must use the template, got %+v", got)
	}
}
