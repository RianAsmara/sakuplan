package postgres

import (
	"context"
	"time"

	"github.com/sakuplan/api/internal/domain"
)

// ListActiveSessions relies on rotation leaving at most one live token per family.
func (s *Store) ListActiveSessions(ctx context.Context, u string, now time.Time) ([]domain.Session, error) {
	rows, err := s.db(ctx).Query(ctx, `SELECT live.family_id,live.user_agent,live.created_at,
		(SELECT min(f.created_at) FROM refresh_sessions f WHERE f.family_id=live.family_id AND f.user_id=live.user_id)
		FROM refresh_sessions live
		WHERE live.user_id=$1 AND live.revoked_at IS NULL AND live.expires_at > $2
		ORDER BY live.created_at DESC,live.family_id`, u, now)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	out := []domain.Session{}
	for rows.Next() {
		var v domain.Session
		if err = rows.Scan(&v.ID, &v.UserAgent, &v.LastActiveAt, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) RevokeUserSessionFamily(ctx context.Context, u, f string, at time.Time) error {
	return s.WithinTransaction(ctx, func(txctx context.Context) error {
		if err := s.lockUserSessions(txctx, u); err != nil {
			return err
		}
		tag, err := s.db(txctx).Exec(txctx, `UPDATE refresh_sessions SET revoked_at=COALESCE(revoked_at,$3) WHERE family_id=$1 AND user_id=$2`, f, u, at)
		if err != nil {
			return mapError(err)
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrNotFound
		}
		return nil
	})
}
