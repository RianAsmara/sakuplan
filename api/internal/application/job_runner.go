package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"runtime/debug"
	"slices"
	"time"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

// JobHandler processes one job. A job can run more than once, so handlers must
// be idempotent. ctx expires before another worker may claim the job.
type JobHandler func(ctx context.Context, job domain.Job) error

// PeriodicJob enqueues one job of Kind for every Every-long slot of time,
// however many workers are running.
type PeriodicJob struct {
	Kind        string
	Every       time.Duration
	MaxAttempts int
}

const (
	jobPollInterval = 5 * time.Second
	jobBackoffBase  = 30 * time.Second
	jobBackoffMax   = 6 * time.Hour

	// JobLease bounds a single run of a job.
	JobLease = 2 * time.Minute
)

// jobLeaseMargin is what is left of the lease to record the outcome.
const jobLeaseMargin = 10 * time.Second

type JobRunner struct {
	jobs     domain.JobRepository
	clock    ports.Clock
	ids      ports.IDGenerator
	logger   *slog.Logger
	handlers map[string]JobHandler
	kinds    []string
	periodic []PeriodicJob
	enqueued map[string]time.Time
}

func NewJobRunner(jobs domain.JobRepository, clock ports.Clock, ids ports.IDGenerator, logger *slog.Logger, handlers map[string]JobHandler, periodic []PeriodicJob) *JobRunner {
	return &JobRunner{jobs: jobs, clock: clock, ids: ids, logger: logger, handlers: handlers, kinds: slices.Sorted(maps.Keys(handlers)), periodic: periodic, enqueued: map[string]time.Time{}}
}

// Run processes jobs until ctx is cancelled. A job already running is finished
// before Run returns.
func (r *JobRunner) Run(ctx context.Context) {
	for ctx.Err() == nil {
		found, err := r.RunOnce(ctx)
		if err != nil && ctx.Err() == nil {
			r.logger.Error("job_poll_failed", "error", err)
		}
		if found && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
		case <-time.After(jobPollInterval):
		}
	}
}

// RunOnce enqueues due periodic jobs, then claims and runs at most one job. It
// reports whether there was one.
func (r *JobRunner) RunOnce(ctx context.Context) (bool, error) {
	if err := r.enqueuePeriodic(ctx); err != nil {
		return false, err
	}
	now := r.clock.Now()
	job, err := r.jobs.Claim(ctx, r.kinds, now, now.Add(JobLease))
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	// From here on a shutdown must not interrupt the job.
	ctx = context.WithoutCancel(ctx)
	log := r.logger.With("job_id", job.ID, "kind", job.Kind, "attempt", job.Attempts)
	if err = r.handle(ctx, job); err == nil {
		job.Status, job.LastError = domain.JobSucceeded, ""
		log.Info("job_succeeded")
	} else {
		job.LastError = jobErrorClass(err)
		if job.Attempts >= job.MaxAttempts {
			job.Status = domain.JobFailed
			log.Error("job_failed", "error_class", job.LastError)
		} else {
			job.Status = domain.JobQueued
			job.RunAt = r.clock.Now().Add(jobBackoff(job.Attempts))
			log.Warn("job_retry_scheduled", "error_class", job.LastError, "run_at", job.RunAt)
		}
	}
	finishCtx, cancel := context.WithTimeout(ctx, jobLeaseMargin)
	defer cancel()
	if err = r.jobs.Finish(finishCtx, job, r.clock.Now()); err != nil {
		return true, fmt.Errorf("record outcome of job %s: %w", job.ID, err)
	}
	return true, nil
}

func (r *JobRunner) handle(ctx context.Context, job domain.Job) (err error) {
	ctx, cancel := context.WithTimeout(ctx, JobLease-jobLeaseMargin)
	defer cancel()
	defer func() {
		// The panic value may hold user data; the stack only holds code locations.
		if recover() != nil {
			r.logger.Error("job_panicked", "job_id", job.ID, "kind", job.Kind, "stack", string(debug.Stack()))
			err = errJobPanicked
		}
	}()
	return r.handlers[job.Kind](ctx, job)
}

func (r *JobRunner) enqueuePeriodic(ctx context.Context) error {
	now := r.clock.Now()
	for _, p := range r.periodic {
		slot := now.UTC().Truncate(p.Every)
		if r.enqueued[p.Kind].Equal(slot) {
			continue
		}
		job := domain.Job{ID: r.ids.New(), Kind: p.Kind, DedupeKey: p.Kind + ":" + slot.Format(time.RFC3339), Payload: []byte(`{}`), MaxAttempts: max(p.MaxAttempts, 1), RunAt: now, CreatedAt: now}
		if _, err := r.jobs.Enqueue(ctx, job); err != nil {
			return fmt.Errorf("enqueue %s: %w", p.Kind, err)
		}
		r.enqueued[p.Kind] = slot
	}
	return nil
}

func jobBackoff(attempts int) time.Duration {
	delay := jobBackoffBase
	for i := 1; i < attempts && delay < jobBackoffMax; i++ {
		delay *= 2
	}
	return min(delay, jobBackoffMax)
}

var errJobPanicked = errors.New("job panicked")

// jobErrorClass reduces an error to a fixed label. Error messages can carry
// user data and must not reach the jobs table or the logs.
func jobErrorClass(err error) string {
	var sqlError interface{ SQLState() string }
	switch {
	case errors.Is(err, errJobPanicked):
		return "PANIC"
	case errors.Is(err, context.DeadlineExceeded):
		return "TIMEOUT"
	case errors.As(err, &sqlError):
		return "SQLSTATE_" + sqlError.SQLState()
	case errors.Is(err, domain.ErrNotFound):
		return "NOT_FOUND"
	case errors.Is(err, domain.ErrConflict):
		return "CONFLICT"
	case errors.Is(err, domain.ErrInvalidInput):
		return "INVALID_INPUT"
	default:
		return "INTERNAL"
	}
}
