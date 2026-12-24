package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/sakuplan/api/internal/domain"
)

type SuggestionRepo struct{ s *Store }

func NewSuggestionRepo(s *Store) *SuggestionRepo { return &SuggestionRepo{s: s} }

func (r *SuggestionRepo) FirstUnbilledExpenseAt(ctx context.Context, userID string) (time.Time, error) {
	var at time.Time
	err := r.s.db(ctx).QueryRow(ctx, `SELECT t.occurred_at FROM financial_transactions t
		WHERE t.user_id=$1 AND t.type='expense' AND t.reversed_by_id IS NULL AND `+notABillPayment+` ORDER BY t.occurred_at LIMIT 1`, userID).Scan(&at)
	return at, mapError(err)
}

func (r *SuggestionRepo) LockActiveBudget(ctx context.Context, userID, budgetID string) error {
	var id string
	err := r.s.db(ctx).QueryRow(ctx, `SELECT id::text FROM budget_periods WHERE id=$1 AND user_id=$2 AND status='active' FOR UPDATE`, budgetID, userID).Scan(&id)
	return mapError(err)
}

const suggestionColumns = `s.id,s.user_id,s.budget_period_id,s.category_id,s.kind,s.reason_code,s.average_amount,s.current_amount,s.suggested_amount,s.status,s.ai_explanation,s.ai_attempted_at,s.created_at,s.updated_at`

func scanSuggestion(row pgx.Row) (domain.BudgetSuggestion, error) {
	var v domain.BudgetSuggestion
	err := row.Scan(&v.ID, &v.UserID, &v.BudgetPeriodID, &v.CategoryID, &v.Kind, &v.ReasonCode, &v.AverageAmount, &v.CurrentAmount, &v.SuggestedAmount, &v.Status, &v.AIExplanation, &v.AIAttemptedAt, &v.CreatedAt, &v.UpdatedAt)
	return v, mapError(err)
}

func (r *SuggestionRepo) SyncPending(ctx context.Context, userID string, candidates []domain.BudgetSuggestion, at time.Time) ([]domain.BudgetSuggestion, error) {
	out := make([]domain.BudgetSuggestion, 0, len(candidates))
	err := r.s.WithinTransaction(ctx, func(txctx context.Context) error {
		ids := make([]string, 0, len(candidates))
		for _, c := range candidates {
			v, err := scanSuggestion(r.s.db(txctx).QueryRow(txctx, `INSERT INTO budget_suggestions AS s
				(id,user_id,budget_period_id,category_id,kind,reason_code,average_amount,current_amount,suggested_amount,status,created_at,updated_at)
				VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,'pending',$10,$10)
				ON CONFLICT (budget_period_id,category_id,suggested_amount) DO UPDATE SET
					status='pending',kind=EXCLUDED.kind,reason_code=EXCLUDED.reason_code,
					average_amount=EXCLUDED.average_amount,current_amount=EXCLUDED.current_amount,updated_at=EXCLUDED.updated_at,
					ai_explanation=CASE WHEN (s.reason_code,s.average_amount,s.current_amount)=(EXCLUDED.reason_code,EXCLUDED.average_amount,EXCLUDED.current_amount) THEN s.ai_explanation ELSE '' END,
					ai_attempted_at=CASE WHEN (s.reason_code,s.average_amount,s.current_amount)=(EXCLUDED.reason_code,EXCLUDED.average_amount,EXCLUDED.current_amount) THEN s.ai_attempted_at END
				WHERE s.user_id=EXCLUDED.user_id AND s.status IN ('pending','superseded')
				RETURNING `+suggestionColumns,
				c.ID, userID, c.BudgetPeriodID, c.CategoryID, c.Kind, c.ReasonCode, c.AverageAmount, c.CurrentAmount, c.SuggestedAmount, at))
			if errors.Is(err, domain.ErrNotFound) {
				continue // already applied or dismissed
			}
			if err != nil {
				return err
			}
			out = append(out, v)
			ids = append(ids, v.ID)
		}
		_, err := r.s.db(txctx).Exec(txctx, `UPDATE budget_suggestions SET status='superseded',updated_at=$3
			WHERE user_id=$1 AND status='pending' AND id<>ALL($2::uuid[])`, userID, ids, at)
		return mapError(err)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SuggestionRepo) Get(ctx context.Context, userID, id string) (domain.BudgetSuggestion, error) {
	return scanSuggestion(r.s.db(ctx).QueryRow(ctx, `SELECT `+suggestionColumns+` FROM budget_suggestions s WHERE s.id=$1 AND s.user_id=$2`, id, userID))
}

func (r *SuggestionRepo) Resolve(ctx context.Context, userID, id string, status domain.SuggestionStatus, at time.Time) error {
	tag, err := r.s.db(ctx).Exec(ctx, `UPDATE budget_suggestions SET status=$3,updated_at=$4
		WHERE id=$1 AND user_id=$2 AND status='pending'`, id, userID, status, at)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrConflict
	}
	return nil
}

func (r *SuggestionRepo) ClaimExplanation(ctx context.Context, userID, id string, retryBefore, at time.Time) (bool, error) {
	tag, err := r.s.db(ctx).Exec(ctx, `UPDATE budget_suggestions SET ai_attempted_at=$4
		WHERE id=$1 AND user_id=$2 AND status='pending' AND ai_explanation='' AND (ai_attempted_at IS NULL OR ai_attempted_at<$3)`, id, userID, retryBefore, at)
	return tag.RowsAffected() == 1, mapError(err)
}

func (r *SuggestionRepo) SaveExplanation(ctx context.Context, v domain.BudgetSuggestion, text string) error {
	_, err := r.s.db(ctx).Exec(ctx, `UPDATE budget_suggestions SET ai_explanation=$3
		WHERE id=$1 AND user_id=$2 AND reason_code=$4 AND average_amount=$5 AND current_amount=$6`, v.ID, v.UserID, text, v.ReasonCode, v.AverageAmount, v.CurrentAmount)
	return mapError(err)
}

func (r *SuggestionRepo) ReserveAICall(ctx context.Context, userID string, day time.Time, limit int) (bool, error) {
	if limit < 1 {
		return false, nil
	}
	tag, err := r.s.db(ctx).Exec(ctx, `INSERT INTO ai_usage AS u (user_id,usage_date,calls) VALUES($1,$2::date,1)
		ON CONFLICT (user_id,usage_date) DO UPDATE SET calls=u.calls+1 WHERE u.calls<$3`, userID, day, limit)
	return tag.RowsAffected() == 1, mapError(err)
}
