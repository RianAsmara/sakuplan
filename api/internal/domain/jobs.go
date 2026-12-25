package domain

import (
	"context"
	"time"
)

type JobStatus string

const (
	JobQueued    JobStatus = "queued"
	JobRunning   JobStatus = "running"
	JobSucceeded JobStatus = "succeeded"
	JobFailed    JobStatus = "failed"

	JobAccountDeletion  = "account_deletion"
	JobNotificationScan = "notification_scan"

	// JobErrorLeaseExpired marks a job whose worker vanished on the last attempt.
	JobErrorLeaseExpired = "LEASE_EXPIRED"
)

type Job struct {
	ID          string
	Kind        string
	DedupeKey   string
	Payload     []byte // JSON
	Status      JobStatus
	Attempts    int
	MaxAttempts int
	RunAt       time.Time
	// LastError is an error class. It must never hold user or financial data.
	LastError string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type JobRepository interface {
	// Enqueue reports false when a job with the same dedupe key already exists.
	Enqueue(context.Context, Job) (bool, error)
	// Claim leases the oldest due job of the given kinds until lockedUntil and
	// counts the attempt. It returns ErrNotFound when nothing is due.
	Claim(ctx context.Context, kinds []string, now, lockedUntil time.Time) (Job, error)
	// Finish stores the outcome (Status, RunAt, LastError) of a claimed job. It
	// returns ErrConflict when another worker has claimed the job since.
	Finish(ctx context.Context, job Job, at time.Time) error
}

// UserDataRepository removes what a deleted account leaves behind.
type UserDataRepository interface {
	// DeleteAll removes every row the user owns except audit events.
	DeleteAll(ctx context.Context, userID string) error
	// DeleteRecords erases what the user entered. Sessions stay, and so does the
	// count of AI calls, or the daily limit could be undone.
	DeleteRecords(ctx context.Context, userID string) error
}
