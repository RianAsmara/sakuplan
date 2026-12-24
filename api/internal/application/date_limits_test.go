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

// Dates come from the client, so the work done per day must have a limit.
func TestBudgetPeriodIsAtMost366Days(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC) // a leap year
	user := domain.User{ID: "u1", Timezone: "Asia/Jakarta"}
	cases := []struct {
		name string
		end  time.Time
		want error
	}{
		{"366 days", time.Date(2028, 12, 31, 0, 0, 0, 0, time.UTC), nil},
		{"367 days", time.Date(2029, 1, 1, 0, 0, 0, 0, time.UTC), domain.ErrInvalidInput},
		{"centuries", time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC), domain.ErrInvalidInput},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			budgets := testkit.NewBudgets()
			svc := application.NewBudgetService(budgets, testkit.NewCategories(), &testkit.Bills{}, &testkit.Audits{}, testkit.UOW{}, testkit.Clock{Time: start}, &testkit.IDs{})
			if _, err := svc.CreateDraft(ctx, "u1", application.CreateBudgetInput{StartDate: start, EndDate: tt.end, ExpectedIncome: 1}); !errors.Is(err, tt.want) {
				t.Errorf("create: got %v, want %v", err, tt.want)
			}
			// A draft stored before the limit existed.
			budgets.ByID["old"] = domain.BudgetPeriod{ID: "old", UserID: "u1", Status: domain.BudgetDraft, StartDate: start, EndDate: tt.end, ExpectedIncome: 1}
			if _, err := svc.Activate(ctx, user, "old", true); !errors.Is(err, tt.want) {
				t.Errorf("activate: got %v, want %v", err, tt.want)
			}
			if tt.want != nil && budgets.ByID["old"].Status != domain.BudgetDraft {
				t.Error("a rejected budget must stay a draft")
			}
		})
	}
}

func TestCashFlowTrendIsAtMost366Points(t *testing.T) {
	start := time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC) // a Monday
	accounts, budgets, bills, goals, clock := testkit.NewAccounts(), testkit.NewBudgets(), &testkit.Bills{}, testkit.NewGoals(), testkit.Clock{Time: start}
	planning := application.NewPlanningService(accounts, budgets, bills, goals, testkit.NewTransactions(nil), clock)
	svc := application.NewReportingService(accounts, budgets, bills, goals, testkit.NewCategories(), testkit.NewTransactions(accounts), planning, clock)
	for groupBy, last := range map[string]time.Time{ // the last day of the 366th point
		"day":   start.AddDate(0, 0, 365),
		"week":  start.AddDate(0, 0, 366*7-1),
		"month": start.AddDate(0, 366, -1),
	} {
		t.Run(groupBy, func(t *testing.T) {
			in := application.CashFlowInput{Start: start, End: last, GroupBy: groupBy}
			report, err := svc.CashFlow(context.Background(), domain.User{ID: "u1"}, in)
			if err != nil || len(report.Trend) != 366 {
				t.Errorf("at the limit: got %d points, %v, want 366", len(report.Trend), err)
			}
			in.End = last.AddDate(0, 0, 1)
			if _, err = svc.CashFlow(context.Background(), domain.User{ID: "u1"}, in); !errors.Is(err, domain.ErrInvalidInput) {
				t.Errorf("one day more: got %v, want invalid input", err)
			}
		})
	}
}
