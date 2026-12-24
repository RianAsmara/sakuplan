package application_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"testing/synctest"
	"time"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/testkit"
)

func scanRunner(notifications *application.NotificationService, jobs domain.JobRepository) *application.JobRunner {
	clock, ids := testkit.Clock{Time: time.Date(2026, 7, 20, 2, 0, 0, 0, time.UTC)}, &testkit.IDs{}
	scanner := application.NewNotificationScanner(notifications, jobs, clock, ids)
	return application.NewJobRunner(jobs, clock, ids, slog.New(slog.NewTextHandler(io.Discard, nil)), map[string]application.JobHandler{domain.JobNotificationScan: scanner.HandleJob}, []application.PeriodicJob{application.NotificationScanPeriodic})
}

func runUntilIdle(t *testing.T, runner *application.JobRunner) {
	t.Helper()
	for {
		found, err := runner.RunOnce(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if !found {
			return
		}
	}
}

func TestScanReachesEveryUserPastAFailingOne(t *testing.T) {
	f := newNotificationFixture(t)
	ids := &testkit.IDs{}
	for range 450 {
		f.addUser(ids.New())
	}
	broken := f.users.ByID["id-002"]
	broken.Timezone = "Mars/Olympus"
	f.users.ByID["id-002"] = broken
	jobs := testkit.NewJobs()

	runUntilIdle(t, scanRunner(f.svc, jobs))

	if got := len(f.messages(domain.NotificationWeeklySummary)); got != 450 {
		t.Fatalf("expected 450 of 451 users scanned, got %d", got)
	}
	// 451 users in pages of 50: nine full pages and one more.
	if len(jobs.Items) != 10 {
		t.Fatalf("expected 10 jobs, got %d", len(jobs.Items))
	}
	for i, job := range jobs.Items {
		if i == 0 && (job.Status != domain.JobQueued || job.LastError != "INVALID_INPUT") {
			t.Fatalf("expected the failing page to wait for a retry: %+v", job)
		}
		if i > 0 && job.Status != domain.JobSucceeded {
			t.Fatalf("job %d: %+v", i, job)
		}
	}
}

// slowUsers answers for the slow users only when the caller gives up.
type slowUsers struct {
	*testkit.Users
	slow map[string]bool
}

func (r slowUsers) GetByID(ctx context.Context, id string) (domain.User, error) {
	if r.slow[id] {
		<-ctx.Done()
		return domain.User{}, ctx.Err()
	}
	return r.Users.GetByID(ctx, id)
}

func TestScanReachesUsersBehindAPageOfSlowOnes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newNotificationFixture(t)
		ids, slow := &testkit.IDs{}, map[string]bool{}
		for range 50 {
			id := ids.New()
			f.addUser(id)
			slow[id] = true
		}
		clock := testkit.Clock{Time: time.Date(2026, 7, 20, 2, 0, 0, 0, time.UTC)}
		planning := application.NewPlanningService(f.accounts, f.budgets, f.bills, f.goals, f.txs, clock)
		svc := application.NewNotificationService(f.repo, slowUsers{f.users, slow}, f.budgets, f.bills, f.goals, f.categories, f.txs, planning, clock, &testkit.IDs{})
		jobs := testkit.NewJobs()

		start := time.Now()
		runUntilIdle(t, scanRunner(svc, jobs))

		// u1 sorts after every slow user.
		if got := len(f.messages(domain.NotificationWeeklySummary)); got != 1 {
			t.Fatalf("expected the last user to be scanned, got %d summaries", got)
		}
		if took := time.Since(start); took >= application.JobLease {
			t.Fatalf("a page of slow users outlived its lease: %v", took)
		}
	})
}
