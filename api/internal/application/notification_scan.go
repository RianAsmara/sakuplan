package application

import (
	"context"
	"encoding/json"
	"time"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

// A page of users that all use up their time still fits in one job lease.
const (
	scanPageSize     = 50
	scanUserTimeout  = 2 * time.Second
	scanMaxAttempts  = 3
	scanJobsInterval = time.Hour
)

// NotificationScanPeriodic starts a scan of all users every hour.
var NotificationScanPeriodic = PeriodicJob{Kind: domain.JobNotificationScan, Every: scanJobsInterval, MaxAttempts: scanMaxAttempts}

// NotificationScanner scans all active users as a chain of jobs, one per page
// of users, so no user depends on earlier ones being scanned quickly.
type NotificationScanner struct {
	notifications *NotificationService
	jobs          domain.JobRepository
	clock         ports.Clock
	ids           ports.IDGenerator
}

func NewNotificationScanner(notifications *NotificationService, jobs domain.JobRepository, clock ports.Clock, ids ports.IDGenerator) *NotificationScanner {
	return &NotificationScanner{notifications: notifications, jobs: jobs, clock: clock, ids: ids}
}

// notificationScanPayload is empty for the first page of a scan. Scan is the
// first job's dedupe key and After the last user ID of the previous page.
type notificationScanPayload struct {
	Scan  string `json:"scan,omitempty"`
	After string `json:"after,omitempty"`
}

// HandleJob scans one page of users. It enqueues the next page first, so a page
// that fails does not hold up the users after it. Running it again is safe.
func (s *NotificationScanner) HandleJob(ctx context.Context, job domain.Job) error {
	var payload notificationScanPayload
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return domain.ErrInvalidInput
	}
	if payload.Scan == "" {
		payload.Scan = job.DedupeKey
	}
	users, err := s.notifications.repo.ActiveUserIDs(ctx, payload.After, scanPageSize)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	if len(users) == scanPageSize {
		payload.After = users[len(users)-1]
		next, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		if _, err := s.jobs.Enqueue(ctx, domain.Job{ID: s.ids.New(), Kind: job.Kind, DedupeKey: payload.Scan + ":" + payload.After, Payload: next, MaxAttempts: scanMaxAttempts, RunAt: now, CreatedAt: now}); err != nil {
			return err
		}
	}
	return s.notifications.scanUsers(ctx, users, now)
}
