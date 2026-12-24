//go:build integration

package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/adapters/system"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

// Without explicit dates the report runs on the user's calendar, so Postgres
// has to bucket in the same timezone the application fills gaps in.
func TestPostgresCashFlowBucketsUseTheReportTimezone(t *testing.T) {
	store, cleanup := startPostgres(t)
	defer cleanup()

	ctx := context.Background()
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 5, 9, 0, 0, 0, jakarta)
	clock := fixedClock{now: now}
	ids := system.NewIDGenerator()
	accounts := postgres.NewAccountRepo(store)
	categories := postgres.NewCategoryRepo(store)
	transactions := postgres.NewTransactionRepo(store)
	budgets := postgres.NewBudgetRepo(store)
	bills := postgres.NewBillRepo(store)
	goals := postgres.NewGoalRepo(store)
	user := createUser(t, postgres.NewUserRepo(store), ids, now)
	cash, err := accounts.Create(ctx, domain.FinancialAccount{ID: ids.New(), UserID: user.ID, Name: "Cash", Type: domain.AccountCash, Currency: "IDR", InitialBalance: 1_000_000, Spendable: true, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	// 1 August 02:00 in Jakarta is still 31 July in UTC.
	_, err = application.NewTransactionService(transactions, accounts, categories, store, clock, ids).Create(ctx, user.ID, application.CreateTransactionInput{
		AccountID: cash.ID, CategoryID: "00000000-0000-4000-8000-000000000101", Amount: 75_000, OccurredAt: time.Date(2026, 8, 1, 2, 0, 0, 0, jakarta), Type: domain.TransactionExpense, IdempotencyKey: "tz-expense-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	planning := application.NewPlanningService(accounts, budgets, bills, goals, transactions, clock)
	reporting := application.NewReportingService(accounts, budgets, bills, goals, categories, transactions, planning, clock)
	for _, groupBy := range []string{"day", "week", "month"} {
		report, err := reporting.CashFlow(ctx, user, application.CashFlowInput{GroupBy: groupBy})
		if err != nil {
			t.Fatal(err)
		}
		if report.Expenses != 75_000 || report.Trend[0].Expenses != 75_000 {
			t.Fatalf("%s: expected the expense in the first bucket, got total %d and trend %+v", groupBy, report.Expenses, report.Trend)
		}
	}
}
