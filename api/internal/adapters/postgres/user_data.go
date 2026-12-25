package postgres

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/sakuplan/api/internal/domain"
)

// userDataTables lists every table holding rows owned through user_id, children
// before the tables they reference. Add new user-owned tables here.
//
// Tables without user_id (transaction_entries, budget_allocations) cascade from
// their parent. The self-references in financial_transactions and
// refresh_sessions are safe because Postgres checks them when the statement
// ends, and one statement removes all of a user's rows.
var userDataTables = []string{
	"notifications",
	"notification_preferences",
	"budget_suggestions",
	"ai_usage",
	"saving_goal_contributions",
	"bill_occurrences",
	"bill_pauses",
	"financial_transactions",
	"budget_periods",
	"recurring_bills",
	"saving_goals",
	"financial_accounts",
	"categories",
	"refresh_sessions",
}

type UserDataRepo struct{ s *Store }

func NewUserDataRepo(s *Store) *UserDataRepo { return &UserDataRepo{s: s} }

func (r *UserDataRepo) DeleteAll(ctx context.Context, userID string) error {
	return r.delete(ctx, userID, userDataTables)
}

func (r *UserDataRepo) DeleteRecords(ctx context.Context, userID string) error {
	return r.delete(ctx, userID, slices.DeleteFunc(slices.Clone(userDataTables), func(table string) bool {
		return table == "ai_usage" || table == "refresh_sessions"
	}))
}

func (r *UserDataRepo) delete(ctx context.Context, userID string, tables []string) error {
	return r.s.WithinTransaction(ctx, func(txctx context.Context) error {
		for _, table := range tables {
			if _, err := r.s.db(txctx).Exec(txctx, "DELETE FROM "+table+" WHERE user_id=$1", userID); err != nil {
				return fmt.Errorf("delete %s: %w", table, err)
			}
		}
		return nil
	})
}

// RequestUserDeletion moves an active user to deletion_pending.
func (s *Store) RequestUserDeletion(ctx context.Context, id string, at time.Time) error {
	return s.updateOneUser(ctx, `UPDATE users SET status='deletion_pending',updated_at=$2 WHERE id=$1 AND status='active'`, id, at)
}

// StartUserOver resets what the onboarding and the plan have set.
func (s *Store) StartUserOver(ctx context.Context, id string, at time.Time) error {
	return s.updateOneUser(ctx, `UPDATE users SET payday=DEFAULT,minimum_buffer=DEFAULT,buffer_released_on=NULL,onboarding_status=DEFAULT,onboarding_key=DEFAULT,onboarding_request_hash=DEFAULT,updated_at=$2
		WHERE id=$1 AND status='active'`, id, at)
}

// SetUserPasswordHash replaces the password of an active user.
func (s *Store) SetUserPasswordHash(ctx context.Context, id, hash string, at time.Time) error {
	tag, err := s.db(ctx).Exec(ctx, `UPDATE users SET password_hash=$2,updated_at=$3 WHERE id=$1 AND status='active'`, id, hash, at)
	if err == nil && tag.RowsAffected() == 0 {
		return domain.ErrConflict
	}
	return mapError(err)
}

// LinkUserToGoogle lets a Google account sign in as an active user.
func (s *Store) LinkUserToGoogle(ctx context.Context, id, subject string, at time.Time) error {
	tag, err := s.db(ctx).Exec(ctx, `UPDATE users SET google_subject=$2,updated_at=$3 WHERE id=$1 AND status='active' AND google_subject IS NULL`, id, subject, at)
	if err == nil && tag.RowsAffected() == 0 {
		return domain.ErrConflict
	}
	return mapError(err)
}

// AnonymizeUser strips personal data from a user awaiting deletion.
func (s *Store) AnonymizeUser(ctx context.Context, id string, at time.Time) error {
	return s.updateOneUser(ctx, `UPDATE users SET status='deleted',email='deleted-'||id||'@deleted.invalid',display_name='',password_hash='',google_subject=NULL,
		currency=DEFAULT,timezone=DEFAULT,payday=DEFAULT,minimum_buffer=DEFAULT,ai_consent=DEFAULT,ai_consent_version=DEFAULT,ai_consent_at=NULL,buffer_released_on=NULL,onboarding_key=DEFAULT,onboarding_request_hash=DEFAULT,updated_at=$2
		WHERE id=$1 AND status='deletion_pending'`, id, at)
}

func (s *Store) updateOneUser(ctx context.Context, query, id string, at time.Time) error {
	tag, err := s.db(ctx).Exec(ctx, query, id, at)
	if err == nil && tag.RowsAffected() == 0 {
		return domain.ErrConflict
	}
	return mapError(err)
}
