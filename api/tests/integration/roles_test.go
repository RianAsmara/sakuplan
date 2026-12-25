//go:build integration

package integration_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

// On the server one role without superuser rights owns the tables and migrates;
// the app has another that may only read and write rows.
func TestPostgresRunsWithoutSuperuserRights(t *testing.T) {
	admin, cleanup := startPostgresPool(t)
	defer cleanup()
	ctx := context.Background()
	exec := func(pool *pgxpool.Pool, sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatalf("%v in %.120s", err, sql)
		}
	}
	connect := func(role string) *pgxpool.Pool {
		t.Helper()
		cfg := admin.Config().Copy()
		cfg.ConnConfig.Database, cfg.ConnConfig.User, cfg.ConnConfig.Password = "roles", role, "test"
		pool, err := pgxpool.NewWithConfig(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		return pool
	}
	exec(admin, `CREATE ROLE test_migrator LOGIN PASSWORD 'test'`)
	exec(admin, `CREATE ROLE test_app LOGIN PASSWORD 'test'`)
	exec(admin, `CREATE DATABASE roles OWNER test_migrator`)
	migrator, app := connect("test_migrator"), connect("test_app")
	defer migrator.Close()
	defer app.Close()
	exec(migrator, `ALTER DEFAULT PRIVILEGES GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO test_app`)

	files, err := filepath.Glob(filepath.Join("..", "..", "db", "migrations", "*.sql")) // in order
	if err != nil || len(files) < 8 {
		t.Fatalf("migrations: %v, %v", files, err)
	}
	var downs []string
	for _, file := range files {
		raw, readErr := os.ReadFile(file)
		if readErr != nil {
			t.Fatal(readErr)
		}
		up, down, _ := strings.Cut(string(raw), "-- +goose Down")
		exec(migrator, up)
		downs = append([]string{down}, downs...)
	}

	now := time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC)
	store := postgres.NewStore(app)
	seedFullUser(t, store, fixedClock{now: now}, "roles@example.com")
	w := newMoneyWorld(t, store, now)
	bill := w.bill(100_000, 20, now)
	for _, active := range []bool{false, true} {
		if _, err = w.paying.SetActive(ctx, w.user, bill.ID, active); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = w.paying.MarkPaid(ctx, w.user.ID, application.MarkBillPaidInput{BillID: bill.ID, DueDate: time.Date(2026, 8, 20, 0, 0, 0, 0, time.UTC), IdempotencyKey: "roles-payment", Timezone: "Asia/Jakarta"}); err != nil {
		t.Fatal(err)
	}
	if w.user, err = w.releasing.SetReleased(ctx, w.user.ID, true); err != nil {
		t.Fatal(err)
	}
	w.wantUntilPayday(900_000)
	jobs := postgres.NewJobRepo(store)
	if _, err = jobs.Enqueue(ctx, domain.Job{ID: w.ids.New(), Kind: "roles_test", DedupeKey: "roles", Payload: []byte(`{}`), Status: domain.JobQueued, MaxAttempts: 1, RunAt: now, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err = postgres.NewUserDataRepo(store).DeleteAll(ctx, w.user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = app.Exec(ctx, `ALTER TABLE users ADD COLUMN forbidden int`); err == nil {
		t.Error("the app role could change a table, so this test proves nothing")
	}
	for _, down := range downs[:3] { // undoing a release needs no more rights
		exec(migrator, down)
	}
}
