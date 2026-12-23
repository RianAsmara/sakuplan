//go:build integration

package integration_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/domain"
)

// Rows written before migration 00006 keep a payment "paid" although it was
// reversed. The migration has to void them, and rolling back has to survive a
// due date that was paid, reversed and paid again.
func TestPostgresVoidOccurrencesMigration(t *testing.T) {
	pool, cleanup := startPostgresPool(t)
	defer cleanup()
	raw, err := os.ReadFile(filepath.Join("..", "..", "db", "migrations", "00006_void_bill_occurrences.sql"))
	if err != nil {
		t.Fatal(err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("no Down section")
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, execErr := pool.Exec(context.Background(), query, args...); execErr != nil {
			t.Fatal(execErr)
		}
	}

	now := time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC)
	w := newMoneyWorld(t, postgres.NewStore(pool), now)
	bill := w.bill(150_000, 10, now)
	payment := func(id, reversedBy string) domain.Transaction {
		t.Helper()
		tx := domain.Transaction{ID: id, UserID: w.user.ID, Type: domain.TransactionExpense, CategoryID: utilitiesCategory, Amount: 150_000, OccurredAt: now, IdempotencyOperation: "test", IdempotencyKey: id, RequestHash: "x", CreatedAt: now, ReversedByID: reversedBy}
		if _, createErr := postgres.NewTransactionRepo(postgres.NewStore(pool)).Create(w.ctx, tx); createErr != nil {
			t.Fatal(createErr)
		}
		return tx
	}
	exec(down)
	const insertOld = `INSERT INTO bill_occurrences(id,bill_id,user_id,due_date,amount,transaction_id,created_at) VALUES($1,$2,$3,$4::date,150000,$5,$6)`
	reversal := payment(w.ids.New(), "")
	reversed, standing := payment(w.ids.New(), reversal.ID), payment(w.ids.New(), "")
	exec(insertOld, w.ids.New(), bill.ID, w.user.ID, "2026-08-10", reversed.ID, now)
	exec(insertOld, w.ids.New(), bill.ID, w.user.ID, "2026-09-10", standing.ID, now)

	exec(up)
	paidDates := func() string {
		t.Helper()
		got, getErr := w.bills.Get(w.ctx, w.user.ID, bill.ID)
		if getErr != nil {
			t.Fatal(getErr)
		}
		dates := make([]string, 0, len(got.PaidDueDates))
		for _, due := range got.PaidDueDates {
			dates = append(dates, due.Format(time.DateOnly))
		}
		return strings.Join(dates, " ")
	}
	if got := paidDates(); got != "2026-09-10" {
		t.Fatalf("after the backfill only September is paid, got %q", got)
	}

	exec(insertOld, w.ids.New(), bill.ID, w.user.ID, "2026-08-10", payment(w.ids.New(), "").ID, now)
	if got := paidDates(); got != "2026-08-10 2026-09-10" {
		t.Fatalf("August can be paid again, got %q", got)
	}
	exec(down)
	exec(up)
	if got := paidDates(); got != "2026-08-10 2026-09-10" {
		t.Fatalf("rolling back and forward must keep the standing payments, got %q", got)
	}
}
