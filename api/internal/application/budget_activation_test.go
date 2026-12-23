package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/testkit"
)

func TestActivateBudgetWarnsAboutAShortfall(t *testing.T) {
	ctx := context.Background()
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 0, 0, 0, 0, time.UTC) }
	user := domain.User{ID: "u1", Timezone: "Asia/Jakarta"}
	// August: savings 200 + buffer 100 + allocations 300 = 600, plus the bills.
	cases := []struct {
		name          string
		income        domain.Money
		bills         []domain.RecurringBill
		paid          []domain.BillOccurrence
		acknowledge   bool
		wantBills     domain.Money
		wantShortfall domain.Money // zero means it activates without a warning
	}{
		{"exactly the income", 1000, []domain.RecurringBill{{ID: "b", Amount: 400, DueDay: 31}}, nil, false, 0, 0},
		{"one rupiah over", 999, []domain.RecurringBill{{ID: "b", Amount: 400, DueDay: 1}}, nil, false, 400, 1},
		{"a paid bill counts in full", 999, []domain.RecurringBill{{ID: "b", Amount: 400, DueDay: 5}}, []domain.BillOccurrence{{BillID: "b", DueDate: day(8, 5)}}, false, 400, 1},
		{"every occurrence counts", 1000, []domain.RecurringBill{{ID: "b", Amount: 100, Frequency: domain.BillWeekly, CreatedAt: day(8, 1)}}, nil, false, 500, 100}, // 1, 8, 15, 22, 29 August
		{"over without any bill", 500, nil, nil, false, 0, 100},
		{"acknowledged", 500, nil, nil, true, 0, 100},
		{"acknowledged without a shortfall", 600, nil, nil, true, 0, 0},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			budgets, categories, audits, bills := testkit.NewBudgets(), testkit.NewCategories(), &testkit.Audits{}, &testkit.Bills{Occurrences: tt.paid}
			expenseCategory(categories, "food", "Makanan")
			for _, b := range tt.bills {
				b.UserID, b.Active = "u1", true
				if b.CreatedAt.IsZero() {
					b.CreatedAt = day(7, 1)
				}
				bills.Items = append(bills.Items, b)
			}
			svc := application.NewBudgetService(budgets, categories, bills, audits, testkit.UOW{}, testkit.Clock{Time: day(8, 5)}, &testkit.IDs{})
			draft, err := svc.CreateDraft(ctx, "u1", application.CreateBudgetInput{StartDate: day(8, 1), EndDate: day(8, 31), ExpectedIncome: tt.income, SavingsCommitment: 200, MinimumBuffer: 100, Allocations: map[string]domain.Money{"food": 300}})
			if err != nil {
				t.Fatal(err)
			}
			activated, err := svc.Activate(ctx, user, draft.ID, tt.acknowledge)

			var got domain.BudgetShortfallError
			if warned := errors.As(err, &got); warned != (tt.wantShortfall > 0 && !tt.acknowledge) {
				t.Fatalf("unexpected result: %v", err)
			} else if warned {
				want := domain.BudgetShortfallError{ExpectedIncome: tt.income, FixedBills: tt.wantBills, SavingsCommitment: 200, MinimumBuffer: 100, Allocations: 300, Shortfall: tt.wantShortfall}
				if got != want {
					t.Fatalf("got %+v, want %+v", got, want)
				}
				if budgets.ByID[draft.ID].Status != domain.BudgetDraft || len(audits.Events) != 0 {
					t.Fatal("a warning must leave the budget a draft")
				}
				return
			}
			if err != nil || activated.Status != domain.BudgetActive {
				t.Fatalf("got %+v, %v, want an active budget", activated, err)
			}
			if overridden := len(audits.Events) == 1 && audits.Events[0].Action == "budget.shortfall_acknowledged"; overridden != (tt.wantShortfall > 0) {
				t.Fatalf("unexpected audit events: %+v", audits.Events)
			}
			if _, err = svc.Activate(ctx, user, draft.ID, true); !errors.Is(err, domain.ErrConflict) {
				t.Fatalf("activating twice: got %v, want a conflict", err)
			}
		})
	}
}

// The app sends local midnight as an instant, which is the day before in UTC.
func TestCreateBudgetStoresDatesInTheUserTimezone(t *testing.T) {
	budgets := testkit.NewBudgets()
	svc := application.NewBudgetService(budgets, testkit.NewCategories(), &testkit.Bills{}, &testkit.Audits{}, testkit.UOW{}, testkit.Clock{Time: time.Date(2026, 8, 31, 17, 30, 0, 0, time.UTC)}, &testkit.IDs{})
	got, err := svc.CreateDraft(context.Background(), "u1", application.CreateBudgetInput{StartDate: time.Date(2026, 8, 31, 17, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 9, 30, 16, 59, 59, 0, time.UTC), ExpectedIncome: 1, Timezone: "Asia/Jakarta"})
	if err != nil {
		t.Fatal(err)
	}
	if got.StartDate.Format(time.DateOnly) != "2026-09-01" || got.EndDate.Format(time.DateOnly) != "2026-09-30" {
		t.Fatalf("got %v to %v, want 1 to 30 September", got.StartDate, got.EndDate)
	}
	// 1 September 00:30 in Jakarta: the budget is active, though UTC is still in August.
	user := domain.User{ID: "u1", Timezone: "Asia/Jakarta"}
	if _, err = svc.Activate(context.Background(), user, got.ID, false); err != nil {
		t.Fatal(err)
	}
	if active, err := svc.Active(context.Background(), user); err != nil || active.ID != got.ID {
		t.Fatalf("active budget: got %+v, %v", active, err)
	}
}
