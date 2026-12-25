package application

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

// deletionConfirmation is the word the user has to type to delete the account.
const deletionConfirmation = "HAPUS"

// startOverConfirmation is another word, so that one request is never taken for
// the other.
const startOverConfirmation = "KOSONGKAN"

const accountDeletionMaxAttempts = 10

type AccountDeletionService struct {
	users    domain.UserRepository
	sessions domain.SessionRepository
	data     domain.UserDataRepository
	jobs     domain.JobRepository
	audits   domain.AuditRepository
	hasher   ports.PasswordHasher
	google   ports.GoogleIdentityProvider
	limiter  ports.AttemptLimiter
	uow      ports.UnitOfWork
	clock    ports.Clock
	ids      ports.IDGenerator
	grace    time.Duration
}

func NewAccountDeletionService(users domain.UserRepository, sessions domain.SessionRepository, data domain.UserDataRepository, jobs domain.JobRepository, audits domain.AuditRepository, hasher ports.PasswordHasher, google ports.GoogleIdentityProvider, limiter ports.AttemptLimiter, uow ports.UnitOfWork, clock ports.Clock, ids ports.IDGenerator, grace time.Duration) *AccountDeletionService {
	return &AccountDeletionService{users: users, sessions: sessions, data: data, jobs: jobs, audits: audits, hasher: hasher, google: google, limiter: limiter, uow: uow, clock: clock, ids: ids, grace: grace}
}

type accountDeletionPayload struct {
	UserID string `json:"user_id"`
}

type RequestDeletionInput struct {
	Confirmation string
	Password     string
	// GoogleIDToken takes the place of the password for a user without one.
	GoogleIDToken string
}

// Request signs the user out everywhere and schedules the purge. It returns
// when the purge is due. The password, or a new sign-in with Google for a user
// without one, is required because a stolen access token
// alone must not be enough to destroy an account.
func (s *AccountDeletionService) Request(ctx context.Context, userID string, in RequestDeletionInput) (time.Time, error) {
	if in.Confirmation != deletionConfirmation || len(in.Password) > maxPasswordLength {
		return time.Time{}, domain.ErrInvalidInput
	}
	if err := s.verifyUser(ctx, userID, in, "user.deletion_denied"); err != nil {
		return time.Time{}, err
	}
	payload, err := json.Marshal(accountDeletionPayload{UserID: userID})
	if err != nil {
		return time.Time{}, err
	}
	now := s.clock.Now()
	scheduledFor := now.Add(s.grace)
	err = s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		if txErr := s.users.RequestDeletion(txctx, userID, now); txErr != nil {
			if errors.Is(txErr, domain.ErrConflict) {
				return domain.ErrInactiveUser
			}
			return txErr
		}
		if txErr := s.sessions.RevokeAllForUser(txctx, userID, now); txErr != nil {
			return txErr
		}
		created, txErr := s.jobs.Enqueue(txctx, domain.Job{ID: s.ids.New(), Kind: domain.JobAccountDeletion, DedupeKey: domain.JobAccountDeletion + ":" + userID, Payload: payload, MaxAttempts: accountDeletionMaxAttempts, RunAt: scheduledFor, CreatedAt: now})
		if txErr != nil {
			return txErr
		}
		if !created {
			// Only possible if an earlier request was undone by hand. Accepting
			// this one would promise a deletion that never runs.
			return domain.ErrConflict
		}
		return s.audits.Append(txctx, domain.AuditEvent{ID: s.ids.New(), ActorType: "user", ActorID: userID, Action: "user.deletion_requested", TargetType: "user", TargetID: userID, OccurredAt: now})
	})
	if err != nil {
		return time.Time{}, err
	}
	return scheduledFor, nil
}

// StartOver erases everything the user entered and leaves the account as a new
// one: the login, the sessions, the name and the settings for AI stay. Doing it
// twice is harmless.
func (s *AccountDeletionService) StartOver(ctx context.Context, userID string, in RequestDeletionInput) (domain.User, error) {
	if in.Confirmation != startOverConfirmation || len(in.Password) > maxPasswordLength {
		return domain.User{}, domain.ErrInvalidInput
	}
	if err := s.verifyUser(ctx, userID, in, "user.start_over_denied"); err != nil {
		return domain.User{}, err
	}
	var out domain.User
	err := s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		// The lock holds back records that are being added at the same time.
		user, err := s.users.GetForUpdate(txctx, userID)
		if err != nil {
			return err
		}
		if user.Status != domain.UserStatusActive {
			return domain.ErrInactiveUser
		}
		now := s.clock.Now()
		if err = s.data.DeleteRecords(txctx, userID); err != nil {
			return err
		}
		if err = s.users.StartOver(txctx, userID, now); err != nil {
			return err
		}
		if err = s.audits.Append(txctx, domain.AuditEvent{ID: s.ids.New(), ActorType: "user", ActorID: userID, Action: "user.started_over", TargetType: "user", TargetID: userID, OccurredAt: now}); err != nil {
			return err
		}
		out, err = s.users.GetByID(txctx, userID)
		return err
	})
	if err != nil {
		return domain.User{}, err
	}
	return out, nil
}

func (s *AccountDeletionService) verifyUser(ctx context.Context, userID string, in RequestDeletionInput, denied string) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Status != domain.UserStatusActive {
		return domain.ErrInactiveUser
	}
	if user.PasswordHash != "" && in.Password == "" || user.PasswordHash == "" && in.GoogleIDToken == "" {
		return domain.ErrInvalidInput
	}
	now := s.clock.Now()
	limitKey := domain.JobAccountDeletion + ":" + userID
	if !s.limiter.Take(limitKey, now) {
		return domain.ErrRateLimited
	}
	reason := ""
	if user.PasswordHash != "" {
		if s.hasher.Verify(user.PasswordHash, in.Password) != nil {
			reason = "wrong_password"
		}
	} else {
		identity, googleErr := s.google.Verify(ctx, in.GoogleIDToken, now)
		if googleErr != nil && !errors.Is(googleErr, domain.ErrInvalidCredentials) {
			return googleErr
		}
		if googleErr != nil || identity.Subject != user.GoogleSubject || !s.google.Use(identity, now) {
			reason = "wrong_google_account"
		}
	}
	if reason != "" {
		if err = s.audits.Append(ctx, domain.AuditEvent{ID: s.ids.New(), ActorType: "user", ActorID: userID, Action: denied, TargetType: "user", TargetID: userID, Reason: reason, OccurredAt: now}); err != nil {
			return err
		}
		return domain.ErrForbidden
	}
	s.limiter.Reset(limitKey)
	return nil
}

// HandleJob purges the account named in an account_deletion job.
func (s *AccountDeletionService) HandleJob(ctx context.Context, job domain.Job) error {
	var payload accountDeletionPayload
	if err := json.Unmarshal(job.Payload, &payload); err != nil || payload.UserID == "" {
		return domain.ErrInvalidInput
	}
	return s.Purge(ctx, payload.UserID)
}

// Purge erases the user's data and anonymizes the account in one transaction.
// It does nothing for an account already deleted, so a job whose outcome was
// lost can run again, and refuses any other account not awaiting deletion.
func (s *AccountDeletionService) Purge(ctx context.Context, userID string) error {
	now := s.clock.Now()
	return s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		// Anonymizing first locks the user row and checks the status atomically.
		err := s.users.Anonymize(txctx, userID, now)
		if errors.Is(err, domain.ErrConflict) {
			user, getErr := s.users.GetByID(txctx, userID)
			if getErr != nil {
				return getErr
			}
			if user.Status == domain.UserStatusDeleted {
				return nil
			}
		}
		if err != nil {
			return err
		}
		if err = s.data.DeleteAll(txctx, userID); err != nil {
			return err
		}
		return s.audits.Append(txctx, domain.AuditEvent{ID: s.ids.New(), ActorType: "system", ActorID: "worker", Action: "user.deleted", TargetType: "user", TargetID: userID, OccurredAt: now})
	})
}
