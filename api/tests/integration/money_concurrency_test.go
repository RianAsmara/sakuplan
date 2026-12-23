//go:build integration

package integration_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

const parallelRequests = 8

// inParallel starts all requests at once and returns their IDs and errors.
func inParallel(request func(i int) (string, error)) (ids []string, errs []error) {
	ids, errs = make([]string, parallelRequests), make([]error, parallelRequests)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range parallelRequests {
		wg.Go(func() {
			<-start
			ids[i], errs[i] = request(i)
		})
	}
	close(start)
	wg.Wait()
	return ids, errs
}

func TestPostgresMoneyMovesOnceUnderConcurrency(t *testing.T) {
	store, cleanup := startPostgres(t)
	defer cleanup()
	now := time.Date(2026, 8, 5, 2, 0, 0, 0, time.UTC)

	// Each case prepares one request; key tells the parallel copies apart.
	cases := []struct {
		name    string
		prepare func(w *moneyWorld) func(key string) (string, error)
		want    domain.Money // cash balance after the request took effect once
	}{
		{"expense", func(w *moneyWorld) func(string) (string, error) {
			return func(key string) (string, error) {
				tx, err := w.txs.Create(w.ctx, w.user.ID, application.CreateTransactionInput{AccountID: w.cash.ID, CategoryID: utilitiesCategory, Amount: 40_000, Type: domain.TransactionExpense, IdempotencyKey: key})
				return tx.ID, err
			}
		}, 960_000},
		{"contribution", func(w *moneyWorld) func(string) (string, error) {
			goal := w.goal(300_000)
			return func(key string) (string, error) {
				c, err := w.saving.Contribute(w.ctx, w.user.ID, application.ContributeInput{GoalID: goal.ID, AccountID: w.cash.ID, Amount: 100_000, IdempotencyKey: key})
				return c.ID, err
			}
		}, 900_000},
		{"bill payment", func(w *moneyWorld) func(string) (string, error) {
			bill := w.bill(150_000, 10, now)
			return func(key string) (string, error) {
				o, err := w.paying.MarkPaid(w.ctx, w.user.ID, application.MarkBillPaidInput{BillID: bill.ID, DueDate: time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC), IdempotencyKey: key, Timezone: w.user.Timezone})
				return o.ID, err
			}
		}, 850_000},
		{"reversal", func(w *moneyWorld) func(string) (string, error) {
			w.income(500_000)
			income, _, err := w.txs.List(w.ctx, w.user.ID, domain.Page{Limit: 1})
			if err != nil {
				w.t.Fatal(err)
			}
			return func(key string) (string, error) {
				tx, err := w.txs.Reverse(w.ctx, w.user.ID, income[0].ID, application.ReverseTransactionInput{Reason: "salah catat", IdempotencyKey: key})
				return tx.ID, err
			}
		}, 1_000_000},
	}
	balance := func(t *testing.T, w *moneyWorld) domain.Money {
		t.Helper()
		got, err := w.accounts.Balance(w.ctx, w.user.ID, w.cash.ID)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	for _, tt := range cases {
		t.Run("the same key: "+tt.name, func(t *testing.T) {
			w := newMoneyWorld(t, store, now)
			request := tt.prepare(w)
			ids, errs := inParallel(func(int) (string, error) { return request("same-key") })
			for i := range ids {
				if errs[i] != nil || ids[i] != ids[0] {
					t.Errorf("request %d: got %q, %v, want %q for all", i, ids[i], errs[i], ids[0])
				}
			}
			if got := balance(t, w); got != tt.want {
				t.Errorf("balance: got %d, want %d", got, tt.want)
			}
		})
		if tt.name != "bill payment" && tt.name != "reversal" {
			continue // two expenses under two keys are two expenses
		}
		t.Run("different keys: "+tt.name, func(t *testing.T) {
			w := newMoneyWorld(t, store, now)
			request := tt.prepare(w)
			_, errs := inParallel(func(int) (string, error) { return request(w.ids.New()) })
			succeeded := 0
			for _, err := range errs {
				if err == nil {
					succeeded++
				} else if !errors.Is(err, domain.ErrConflict) {
					t.Errorf("got %v, want a conflict", err)
				}
			}
			if got := balance(t, w); succeeded != 1 || got != tt.want {
				t.Errorf("%d requests succeeded and the balance is %d, want 1 and %d", succeeded, got, tt.want)
			}
		})
	}
}
