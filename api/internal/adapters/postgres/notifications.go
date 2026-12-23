package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/sakuplan/api/internal/domain"
)

type NotificationRepo struct{ s *Store }

func NewNotificationRepo(s *Store) *NotificationRepo { return &NotificationRepo{s: s} }

func (r *NotificationRepo) Preferences(ctx context.Context, userID string) (domain.NotificationPreferences, error) {
	var p domain.NotificationPreferences
	err := r.s.db(ctx).QueryRow(ctx, `SELECT bill_reminder,budget_80,budget_exceeded,daily_spending,goal_behind,weekly_summary
		FROM notification_preferences WHERE user_id=$1`, userID).
		Scan(&p.BillReminder, &p.Budget80, &p.BudgetExceeded, &p.DailySpending, &p.GoalBehind, &p.WeeklySummary)
	return p, mapError(err)
}

func (r *NotificationRepo) SavePreferences(ctx context.Context, userID string, p domain.NotificationPreferences, at time.Time) error {
	_, err := r.s.db(ctx).Exec(ctx, `INSERT INTO notification_preferences(user_id,bill_reminder,budget_80,budget_exceeded,daily_spending,goal_behind,weekly_summary,updated_at)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (user_id) DO UPDATE SET bill_reminder=EXCLUDED.bill_reminder,budget_80=EXCLUDED.budget_80,budget_exceeded=EXCLUDED.budget_exceeded,
			daily_spending=EXCLUDED.daily_spending,goal_behind=EXCLUDED.goal_behind,weekly_summary=EXCLUDED.weekly_summary,updated_at=EXCLUDED.updated_at`,
		userID, p.BillReminder, p.Budget80, p.BudgetExceeded, p.DailySpending, p.GoalBehind, p.WeeklySummary, at)
	return mapError(err)
}

func (r *NotificationRepo) Add(ctx context.Context, n domain.Notification) error {
	_, err := r.s.db(ctx).Exec(ctx, `INSERT INTO notifications(id,user_id,type,message,dedupe_key,read_at,created_at)
		VALUES($1,$2,$3,$4,$5,NULL,$6) ON CONFLICT (user_id,dedupe_key) DO NOTHING`,
		n.ID, n.UserID, n.Type, n.Message, n.DedupeKey, n.CreatedAt)
	return mapError(err)
}

const notificationColumns = `id,user_id,type,message,dedupe_key,read_at,created_at`

func scanNotification(row pgx.Row) (domain.Notification, error) {
	var n domain.Notification
	err := row.Scan(&n.ID, &n.UserID, &n.Type, &n.Message, &n.DedupeKey, &n.ReadAt, &n.CreatedAt)
	return n, mapError(err)
}

func (r *NotificationRepo) List(ctx context.Context, userID string, p domain.Page) ([]domain.Notification, string, error) {
	p = p.Normalized()
	rows, err := r.s.db(ctx).Query(ctx, `SELECT `+notificationColumns+` FROM notifications
		WHERE user_id=$1 AND ($2='' OR (created_at,id)<(SELECT created_at,id FROM notifications WHERE id=NULLIF($2,'')::uuid AND user_id=$1))
		ORDER BY created_at DESC,id DESC LIMIT $3`, userID, p.Cursor, p.Limit+1)
	if err != nil {
		return nil, "", mapError(err)
	}
	defer rows.Close()
	out := []domain.Notification{}
	for rows.Next() {
		n, scanErr := scanNotification(rows)
		if scanErr != nil {
			return nil, "", scanErr
		}
		out = append(out, n)
	}
	if err = rows.Err(); err != nil {
		return nil, "", mapError(err)
	}
	next := ""
	if len(out) > p.Limit {
		out = out[:p.Limit]
		next = out[p.Limit-1].ID
	}
	return out, next, nil
}

func (r *NotificationRepo) UnreadCount(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.s.db(ctx).QueryRow(ctx, `SELECT count(*) FROM notifications WHERE user_id=$1 AND read_at IS NULL`, userID).Scan(&count)
	return count, mapError(err)
}

func (r *NotificationRepo) MarkRead(ctx context.Context, userID, id string, at time.Time) (domain.Notification, error) {
	return scanNotification(r.s.db(ctx).QueryRow(ctx, `UPDATE notifications SET read_at=COALESCE(read_at,$3)
		WHERE id=$1 AND user_id=$2 RETURNING `+notificationColumns, id, userID, at))
}

func (r *NotificationRepo) SpendingExcludingBills(ctx context.Context, userID string, start, end time.Time) (domain.DaySpending, error) {
	var d domain.DaySpending
	// The account filter matches LiquidBalance, so adding Liquid back to that
	// balance restores exactly what these expenses took from it.
	err := r.s.db(ctx).QueryRow(ctx, `SELECT COALESCE(SUM(t.amount),0),COALESCE(SUM(l.amount),0)
		FROM financial_transactions t
		LEFT JOIN LATERAL (
			SELECT SUM(e.amount) amount FROM transaction_entries e
			JOIN financial_accounts a ON a.id=e.account_id
			WHERE e.transaction_id=t.id AND e.direction='debit' AND a.spendable AND a.archived_at IS NULL
		) l ON true
		WHERE t.user_id=$1 AND t.type='expense' AND t.reversed_by_id IS NULL AND t.occurred_at>=$2 AND t.occurred_at<$3
			AND NOT EXISTS (SELECT 1 FROM bill_occurrences o WHERE o.transaction_id=t.id)`, userID, start, end).Scan(&d.Total, &d.Liquid)
	return d, mapError(err)
}

func (r *NotificationRepo) ActiveUserIDs(ctx context.Context, afterID string, limit int) ([]string, error) {
	rows, err := r.s.db(ctx).Query(ctx, `SELECT id::text FROM users
		WHERE status='active' AND ($1='' OR id>NULLIF($1,'')::uuid) ORDER BY id LIMIT $2`, afterID, limit)
	if err != nil {
		return nil, mapError(err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	return ids, mapError(err)
}
