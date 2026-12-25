package application_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/testkit"
)

func actions(audits *testkit.Audits) []string {
	out := []string{}
	for _, e := range audits.Events {
		out = append(out, e.ActorID+" "+e.Action+" "+e.TargetType+" "+e.TargetID)
	}
	return out
}

func TestStopAndStartABill(t *testing.T) {
	ctx := context.Background()
	user := domain.User{ID: "u1", Timezone: "Asia/Jakarta"}
	clock := &testkit.Clock{Time: time.Date(2026, 8, 4, 17, 30, 0, 0, time.UTC)} // 5 August in Jakarta
	audits, bills := &testkit.Audits{}, &testkit.Bills{Items: []domain.RecurringBill{{ID: "b1", UserID: "u1", AccountID: "a1", Amount: 100, DueDay: 5, Active: true, CreatedAt: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)}}}
	accounts := testkit.NewAccounts()
	accounts.ByID["a1"] = domain.FinancialAccount{ID: "a1", UserID: "u1"}
	svc := application.NewBillService(bills, accounts, testkit.NewCategories(), testkit.NewTransactions(nil), audits, testkit.UOW{}, clock, &testkit.IDs{})

	for name, call := range map[string]func() error{
		"another user's bill": func() error { _, err := svc.SetActive(ctx, domain.User{ID: "u2"}, "b1", false); return err },
		"no such bill":        func() error { _, err := svc.SetActive(ctx, user, "b2", false); return err },
	} {
		if err := call(); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("%s: got %v, want not found", name, err)
		}
	}
	for range 2 { // the second changes nothing
		if bill, err := svc.SetActive(ctx, user, "b1", false); err != nil || bill.Active {
			t.Fatalf("stop: got %+v, %v", bill, err)
		}
	}
	clock.Time = clock.Time.AddDate(0, 2, 0) // 5 October
	for range 2 {
		bill, err := svc.SetActive(ctx, user, "b1", true)
		if err != nil || !bill.Active {
			t.Fatalf("start: got %+v, %v", bill, err)
		}
		// July and August were unpaid when it was stopped; September was skipped.
		if got := len(bill.UnpaidOccurrences(clock.Time.Add(7*time.Hour), time.UTC)); got != 3 {
			t.Fatalf("got %d unpaid, want July, August and October", got)
		}
	}
	if got, want := actions(audits), []string{"u1 bill.stopped bill b1", "u1 bill.resumed bill b1"}; !slices.Equal(got, want) {
		t.Fatalf("audit: got %v, want %v", got, want)
	}
}

func TestArchiveAndReactivateAGoal(t *testing.T) {
	ctx := context.Background()
	accounts, goals, audits := testkit.NewAccounts(), testkit.NewGoals(), &testkit.Audits{}
	_, _ = accounts.Create(ctx, domain.FinancialAccount{ID: "a1", UserID: "u1", InitialBalance: 1_000})
	_, _ = goals.Create(ctx, domain.SavingGoal{ID: "g1", UserID: "u1", Name: "Umrah", TargetAmount: 1_000, Status: domain.GoalActive})
	txs := testkit.NewTransactions(accounts)
	svc := application.NewGoalService(goals, accounts, txs, audits, testkit.UOW{}, testkit.Clock{Time: time.Now()}, &testkit.IDs{})
	in := application.ContributeInput{GoalID: "g1", AccountID: "a1", Amount: 100, IdempotencyKey: "before-archiving"}
	first, err := svc.Contribute(ctx, "u1", in)
	if err != nil {
		t.Fatal(err)
	}
	if note := txs.ByID[first.TransactionID].Note; note != "Menabung untuk Umrah" {
		t.Errorf("the history says %q", note)
	}

	for _, status := range []domain.GoalStatus{"", "completed", "unknown"} {
		if _, err = svc.SetStatus(ctx, "u1", "g1", status); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("status %q: got %v, want invalid input", status, err)
		}
	}
	if _, err = svc.SetStatus(ctx, "u2", "g1", domain.GoalArchived); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("another user: got %v, want not found", err)
	}
	for range 2 {
		if goal, setErr := svc.SetStatus(ctx, "u1", "g1", domain.GoalArchived); setErr != nil || goal.Status != domain.GoalArchived {
			t.Fatalf("archive: got %+v, %v", goal, setErr)
		}
	}
	if again, retryErr := svc.Contribute(ctx, "u1", in); retryErr != nil || again.ID != first.ID {
		t.Errorf("a retry must still find its contribution: got %+v, %v", again, retryErr)
	}
	in.IdempotencyKey = "after-archiving"
	if _, err = svc.Contribute(ctx, "u1", in); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("saving toward an archived goal: got %v, want a conflict", err)
	}
	if goal, setErr := svc.SetStatus(ctx, "u1", "g1", domain.GoalActive); setErr != nil || goal.Status != domain.GoalActive {
		t.Fatalf("reactivate: got %+v, %v", goal, setErr)
	}
	if got, want := actions(audits), []string{"u1 goal.archived goal g1", "u1 goal.reactivated goal g1"}; !slices.Equal(got, want) {
		t.Fatalf("audit: got %v, want %v", got, want)
	}
}
