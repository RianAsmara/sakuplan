//go:build integration

package integration_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/adapters/system"
	"github.com/sakuplan/api/internal/domain"
)

func TestPostgresConcurrentClaimersNeverShareAJob(t *testing.T) {
	store, cleanup := startPostgres(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC)
	ids := system.NewIDGenerator()
	jobs := postgres.NewJobRepo(store)
	const total = 40
	for i := range total {
		if created, err := jobs.Enqueue(ctx, domain.Job{ID: ids.New(), Kind: "test", DedupeKey: fmt.Sprintf("test:%d", i), Payload: []byte(`{}`), MaxAttempts: 3, RunAt: now, CreatedAt: now}); err != nil || !created {
			t.Fatalf("enqueue: created %v, error %v", created, err)
		}
	}

	var mu sync.Mutex
	claims := map[string]int{}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for {
				job, err := jobs.Claim(ctx, []string{"test"}, now, now.Add(time.Minute))
				if errors.Is(err, domain.ErrNotFound) {
					return
				}
				if err != nil {
					t.Error(err)
					return
				}
				mu.Lock()
				claims[job.ID]++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	sum := 0
	for id, n := range claims {
		sum += n
		if n != 1 {
			t.Errorf("job %s was claimed %d times", id, n)
		}
	}
	if len(claims) != total || sum != total {
		t.Fatalf("expected %d claims, got %d for %d jobs", total, sum, len(claims))
	}
}

func TestPostgresJobLifecycle(t *testing.T) {
	store, cleanup := startPostgres(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC)
	jobs := postgres.NewJobRepo(store)
	kinds := []string{"test"}
	job := domain.Job{ID: system.NewIDGenerator().New(), Kind: "test", DedupeKey: "test:1", Payload: []byte(`{"user_id":"x"}`), MaxAttempts: 2, RunAt: now.Add(time.Hour), CreatedAt: now}
	if _, err := jobs.Enqueue(ctx, job); err != nil {
		t.Fatal(err)
	}
	job.ID = system.NewIDGenerator().New()
	if created, err := jobs.Enqueue(ctx, job); err != nil || created {
		t.Fatalf("expected the dedupe key to win: created %v, error %v", created, err)
	}
	none := func(at time.Time, claimKinds []string) {
		t.Helper()
		if got, err := jobs.Claim(ctx, claimKinds, at, at.Add(time.Minute)); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("expected nothing to claim, got %+v, error %v", got, err)
		}
	}
	none(now, kinds)
	now = now.Add(time.Hour)
	none(now, []string{"other"})

	first, err := jobs.Claim(ctx, kinds, now, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if first.Attempts != 1 || first.Status != domain.JobRunning || string(first.Payload) != `{"user_id": "x"}` {
		t.Fatalf("unexpected claim: %+v", first)
	}
	none(now.Add(30*time.Second), kinds)

	// The lease ran out: the job is claimable again and the old claim is void.
	now = now.Add(2 * time.Minute)
	second, err := jobs.Claim(ctx, kinds, now, now.Add(time.Minute))
	if err != nil || second.Attempts != 2 {
		t.Fatalf("expected a second claim, got %+v, error %v", second, err)
	}
	first.Status = domain.JobSucceeded
	if err = jobs.Finish(ctx, first, now); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected the superseded claim to be refused, got %v", err)
	}
	// The last attempt ran out as well, so the job fails instead of looping.
	now = now.Add(2 * time.Minute)
	none(now, kinds)
	second.Status = domain.JobSucceeded
	if err = jobs.Finish(ctx, second, now); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected the failed job to stay failed, got %v", err)
	}
}
