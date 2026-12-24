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
)

func TestPostgresBillPausesMigration(t *testing.T) {
	pool, cleanup := startPostgresPool(t)
	defer cleanup()
	raw, err := os.ReadFile(filepath.Join("..", "..", "db", "migrations", "00007_bill_pauses.sql"))
	if err != nil {
		t.Fatal(err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("no Down section")
	}
	now := time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC)
	w := newMoneyWorld(t, postgres.NewStore(pool), now)
	saved := w.contribute(w.goal(100_000).ID, 50_000, now)
	w.income(1_000)
	note := func() (out string) {
		t.Helper()
		if scanErr := pool.QueryRow(context.Background(), `SELECT note FROM financial_transactions WHERE id=$1`, saved.TransactionID).Scan(&out); scanErr != nil {
			t.Fatal(scanErr)
		}
		return out
	}
	for _, step := range []struct{ sql, want string }{
		{down, "saving goal contribution"},
		{up, "Menabung untuk Darurat"},
	} {
		if _, err = pool.Exec(context.Background(), step.sql); err != nil {
			t.Fatal(err)
		}
		if got := note(); got != step.want {
			t.Fatalf("note: got %q, want %q", got, step.want)
		}
	}
	w.wantUntilPayday(901_000) // 951.000 - 50.000 left to save
}
