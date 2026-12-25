package testkit

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/sakuplan/api/internal/domain"
)

// Jobs mirrors the background_jobs table, including leases and claim fencing.
type Jobs struct {
	mu          sync.Mutex
	Items       []domain.Job
	lockedUntil map[string]time.Time
}

func NewJobs() *Jobs { return &Jobs{lockedUntil: map[string]time.Time{}} }

func (r *Jobs) Enqueue(_ context.Context, j domain.Job) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, v := range r.Items {
		if v.DedupeKey == j.DedupeKey {
			return false, nil
		}
	}
	j.Status, j.Attempts, j.LastError, j.UpdatedAt = domain.JobQueued, 0, "", j.CreatedAt
	r.Items = append(r.Items, j)
	return true, nil
}

func (r *Jobs) Claim(_ context.Context, kinds []string, now, lockedUntil time.Time) (domain.Job, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var next *domain.Job
	for i := range r.Items {
		j := &r.Items[i]
		expired := j.Status == domain.JobRunning && r.lockedUntil[j.ID].Before(now)
		if expired && j.Attempts >= j.MaxAttempts {
			j.Status, j.LastError, j.UpdatedAt = domain.JobFailed, domain.JobErrorLeaseExpired, now
			continue
		}
		due := j.Status == domain.JobQueued && !j.RunAt.After(now)
		if !slices.Contains(kinds, j.Kind) || (!due && !expired) {
			continue
		}
		if next == nil || j.RunAt.Before(next.RunAt) {
			next = j
		}
	}
	if next == nil {
		return domain.Job{}, domain.ErrNotFound
	}
	next.Status, next.UpdatedAt = domain.JobRunning, now
	next.Attempts++
	r.lockedUntil[next.ID] = lockedUntil
	return *next, nil
}

func (r *Jobs) Finish(_ context.Context, j domain.Job, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.Items {
		v := &r.Items[i]
		if v.ID == j.ID && v.Attempts == j.Attempts && v.Status == domain.JobRunning {
			v.Status, v.RunAt, v.LastError, v.UpdatedAt = j.Status, j.RunAt, j.LastError, at
			return nil
		}
	}
	return domain.ErrConflict
}

// UserData records whose data was deleted.
type UserData struct {
	Deleted []string
	Records []string // of whom only the records were deleted
	Err     error
}

func (r *UserData) DeleteAll(_ context.Context, userID string) error {
	if r.Err != nil {
		return r.Err
	}
	r.Deleted = append(r.Deleted, userID)
	return nil
}

func (r *UserData) DeleteRecords(_ context.Context, userID string) error {
	if r.Err == nil {
		r.Records = append(r.Records, userID)
	}
	return r.Err
}

func (r *Users) StartOver(_ context.Context, id string, at time.Time) error {
	return r.transition(id, domain.UserStatusActive, func(u *domain.User) {
		u.Payday, u.MinimumBuffer, u.BufferReleasedOn, u.Onboarding, u.UpdatedAt = 25, 0, nil, domain.OnboardingState{Status: domain.OnboardingPending}, at
	})
}

func (r *Users) RequestDeletion(_ context.Context, id string, at time.Time) error {
	return r.transition(id, domain.UserStatusActive, func(u *domain.User) {
		u.Status, u.UpdatedAt = domain.UserStatusDeletionPending, at
	})
}

func (r *Users) Anonymize(_ context.Context, id string, at time.Time) error {
	return r.transition(id, domain.UserStatusDeletionPending, func(u *domain.User) {
		*u = domain.User{ID: u.ID, Email: "deleted-" + u.ID + "@deleted.invalid", Status: domain.UserStatusDeleted, Role: u.Role, Currency: "IDR", Timezone: "Asia/Jakarta", Payday: 25, AcceptedTermsVersion: u.AcceptedTermsVersion, AcceptedPrivacyVersion: u.AcceptedPrivacyVersion, CreatedAt: u.CreatedAt, UpdatedAt: at}
	})
}

func (r *Users) transition(id string, from domain.UserStatus, apply func(*domain.User)) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.ByID[id]
	if !ok || u.Status != from {
		return domain.ErrConflict
	}
	apply(&u)
	r.ByID[id] = u
	return nil
}

func (r *Users) GetForUpdate(ctx context.Context, id string) (domain.User, error) {
	return r.GetByID(ctx, id)
}

func (r *Users) SetPasswordHash(_ context.Context, id, hash string, at time.Time) error {
	return r.transition(id, domain.UserStatusActive, func(u *domain.User) {
		u.PasswordHash, u.UpdatedAt = hash, at
	})
}
