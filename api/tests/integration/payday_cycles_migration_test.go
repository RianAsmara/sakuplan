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

// The figures of a user who already has data must be the same before and after.
func TestPostgresPaydayCyclesMigration(t *testing.T) {
	pool, cleanup := startPostgresPool(t)
	defer cleanup()
	raw, err := os.ReadFile(filepath.Join("..", "..", "db", "migrations", "00008_payday_cycles.sql"))
	if err != nil {
		t.Fatal(err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("no Down section")
	}
	ctx := context.Background()
	now := time.Date(2026, 8, 4, 18, 0, 0, 0, time.UTC) // 5 August in Jakarta, 4 August in New York
	store := postgres.NewStore(pool)
	jakarta, newYork, odd := newMoneyWorld(t, store, now), newMoneyWorld(t, store, now), newMoneyWorld(t, store, now)
	for w, zone := range map[*moneyWorld]string{newYork: "America/New_York", odd: "Local"} { // Go accepts Local, PostgreSQL does not
		w.user.Timezone = zone
		if _, err = w.users.UpdateProfile(ctx, w.user); err != nil {
			t.Fatal(err)
		}
	}
	starts := map[*moneyWorld]string{jakarta: "2026-08-05", newYork: "2026-08-04", odd: "2026-08-05"}
	goalIDs := map[*moneyWorld]string{}
	for w := range starts {
		goalIDs[w] = w.goal(300_000).ID
		w.contribute(goalIDs[w], 100_000, now)
		w.bill(50_000, 20, now)
	}
	for _, sql := range []string{down, up} {
		if _, err = pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	// An app version from before this migration still adds goals.
	if _, err = pool.Exec(ctx, `INSERT INTO saving_goals(id,user_id,name,target_amount,monthly_commitment,priority,status,created_at,updated_at) VALUES($1,$2,'Lama',1,0,0,'active',now(),now())`, jakarta.ids.New(), jakarta.user.ID); err != nil {
		t.Errorf("a goal without a start: %v", err)
	}
	for w, want := range starts {
		g, getErr := w.goals.Get(ctx, w.user.ID, goalIDs[w])
		if getErr != nil || g.CommitmentStartsOn.Format(time.DateOnly) != want || g.MonthlyCommitment != 300_000 {
			t.Errorf("%s: got %+v, %v, want a commitment of 300.000 from %s", w.user.Timezone, g, getErr, want)
		}
		bills, listErr := w.bills.List(ctx, w.user.ID, true)
		if listErr != nil || len(bills) != 1 || !bills[0].FirstDueDate.IsZero() {
			t.Errorf("bills: got %+v, %v, want one that starts by itself", bills, listErr)
		}
		w.wantUntilPayday(650_000) // 900.000 - 200.000 - 50.000
	}
}
