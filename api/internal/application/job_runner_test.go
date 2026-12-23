package application_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/testkit"
)

type movingClock struct{ now time.Time }

func (c *movingClock) Now() time.Time { return c.now }

func TestJobRunnerRetriesWithBackoffThenFails(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)
	clock, jobs := &movingClock{now: start}, testkit.NewJobs()
	var logs bytes.Buffer
	runner := application.NewJobRunner(jobs, clock, &testkit.IDs{}, slog.New(slog.NewTextHandler(&logs, nil)), map[string]application.JobHandler{
		"flaky": func(context.Context, domain.Job) error {
			return fmt.Errorf("balance 1250000 for a@example.com: %w", domain.ErrConflict)
		},
		"panics": func(context.Context, domain.Job) error { panic("a@example.com") },
	}, nil)
	_, _ = jobs.Enqueue(ctx, domain.Job{ID: "flaky", Kind: "flaky", DedupeKey: "flaky", MaxAttempts: 3, RunAt: start})
	_, _ = jobs.Enqueue(ctx, domain.Job{ID: "panics", Kind: "panics", DedupeKey: "panics", MaxAttempts: 1, RunAt: start.Add(time.Second)})
	_, _ = jobs.Enqueue(ctx, domain.Job{ID: "unknown", Kind: "unknown", DedupeKey: "unknown", MaxAttempts: 1, RunAt: start})

	run := func(want bool) {
		t.Helper()
		if found, err := runner.RunOnce(ctx); err != nil || found != want {
			t.Fatalf("RunOnce: found %v, error %v", found, err)
		}
	}
	run(true)
	if got := jobs.Items[0]; got.Status != domain.JobQueued || !got.RunAt.Equal(start.Add(30*time.Second)) || got.LastError != "CONFLICT" {
		t.Fatalf("unexpected first retry: %+v", got)
	}
	run(false)
	clock.now = start.Add(time.Second)
	run(true)
	if got := jobs.Items[1]; got.Status != domain.JobFailed || got.LastError != "PANIC" {
		t.Fatalf("a panic on the last attempt must fail the job: %+v", got)
	}
	clock.now = start.Add(time.Minute)
	run(true)
	if got := jobs.Items[0]; !got.RunAt.Equal(clock.now.Add(time.Minute)) {
		t.Fatalf("expected the delay to double: %+v", got)
	}
	clock.now = clock.now.Add(time.Hour)
	run(true)
	if got := jobs.Items[0]; got.Status != domain.JobFailed || got.Attempts != 3 {
		t.Fatalf("expected the job to stay failed: %+v", got)
	}
	run(false)
	if got := jobs.Items[2]; got.Attempts != 0 {
		t.Fatalf("a kind without a handler must be left alone: %+v", got)
	}
	if out := logs.String(); strings.Contains(out, "example.com") || strings.Contains(out, "1250000") {
		t.Fatalf("logs leaked error details: %s", out)
	}
}

func TestJobRunnerEnqueuesOnePeriodicJobPerSlot(t *testing.T) {
	ctx := context.Background()
	clock, jobs := &movingClock{now: time.Date(2026, 8, 5, 9, 59, 0, 0, time.UTC)}, testkit.NewJobs()
	ran := 0
	newRunner := func() *application.JobRunner {
		return application.NewJobRunner(jobs, clock, &testkit.IDs{}, slog.New(slog.DiscardHandler), map[string]application.JobHandler{
			"scan": func(context.Context, domain.Job) error { ran++; return nil },
		}, []application.PeriodicJob{{Kind: "scan", Every: time.Hour, MaxAttempts: 3}})
	}
	first, second := newRunner(), newRunner()
	for range 2 {
		for _, runner := range []*application.JobRunner{first, second} {
			if _, err := runner.RunOnce(ctx); err != nil {
				t.Fatal(err)
			}
		}
	}
	if ran != 1 {
		t.Fatalf("expected one run in the first hour, got %d", ran)
	}
	clock.now = clock.now.Add(time.Minute)
	if _, err := first.RunOnce(ctx); err != nil || ran != 2 {
		t.Fatalf("expected a second run in the next hour, got %d, error %v", ran, err)
	}
}

func TestJobRunnerFinishesTheRunningJobOnShutdown(t *testing.T) {
	jobs := testkit.NewJobs()
	now := time.Now()
	_, _ = jobs.Enqueue(context.Background(), domain.Job{ID: "slow", Kind: "slow", DedupeKey: "slow", MaxAttempts: 1, RunAt: now})
	_, _ = jobs.Enqueue(context.Background(), domain.Job{ID: "next", Kind: "slow", DedupeKey: "next", MaxAttempts: 1, RunAt: now})
	started, release := make(chan struct{}), make(chan struct{})
	runner := application.NewJobRunner(jobs, testkit.Clock{Time: now}, &testkit.IDs{}, slog.New(slog.DiscardHandler), map[string]application.JobHandler{
		"slow": func(ctx context.Context, _ domain.Job) error {
			close(started)
			<-release
			return ctx.Err()
		},
	}, nil)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); runner.Run(ctx) }()
	<-started
	cancel()
	select {
	case <-done:
		t.Fatal("Run returned while a job was running")
	case <-time.After(20 * time.Millisecond):
	}
	close(release)
	<-done
	if jobs.Items[0].Status != domain.JobSucceeded || jobs.Items[1].Status != domain.JobQueued {
		t.Fatalf("expected only the running job to finish: %+v", jobs.Items)
	}
}
