package postgres

import (
	"context"
	"time"

	"github.com/sakuplan/api/internal/domain"
)

type JobRepo struct{ s *Store }

func NewJobRepo(s *Store) *JobRepo { return &JobRepo{s: s} }

func (r *JobRepo) Enqueue(ctx context.Context, j domain.Job) (bool, error) {
	tag, err := r.s.db(ctx).Exec(ctx, `INSERT INTO background_jobs(id,kind,dedupe_key,payload,status,max_attempts,run_at,created_at,updated_at) VALUES($1,$2,$3,$4,'queued',$5,$6,$7,$7) ON CONFLICT (dedupe_key) DO NOTHING`, j.ID, j.Kind, j.DedupeKey, j.Payload, j.MaxAttempts, j.RunAt, j.CreatedAt)
	return tag.RowsAffected() == 1, mapError(err)
}

func (r *JobRepo) Claim(ctx context.Context, kinds []string, now, lockedUntil time.Time) (domain.Job, error) {
	// A worker that died on the last attempt never recorded the failure.
	if _, err := r.s.db(ctx).Exec(ctx, `UPDATE background_jobs SET status='failed',locked_until=NULL,last_error=$2,updated_at=$1 WHERE status='running' AND locked_until < $1 AND attempts >= max_attempts`, now, domain.JobErrorLeaseExpired); err != nil {
		return domain.Job{}, mapError(err)
	}
	var j domain.Job
	err := r.s.db(ctx).QueryRow(ctx, `UPDATE background_jobs SET status='running',attempts=attempts+1,locked_until=$3,updated_at=$2
		WHERE id=(
			SELECT id FROM background_jobs
			WHERE kind=ANY($1) AND attempts < max_attempts
			AND ((status='queued' AND run_at <= $2) OR (status='running' AND locked_until < $2))
			ORDER BY run_at,id LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id,kind,dedupe_key,payload,status,attempts,max_attempts,run_at,last_error,created_at,updated_at`, kinds, now, lockedUntil).
		Scan(&j.ID, &j.Kind, &j.DedupeKey, &j.Payload, &j.Status, &j.Attempts, &j.MaxAttempts, &j.RunAt, &j.LastError, &j.CreatedAt, &j.UpdatedAt)
	return j, mapError(err)
}

// Finish uses the attempt number to recognise a claim that has been superseded.
func (r *JobRepo) Finish(ctx context.Context, j domain.Job, at time.Time) error {
	tag, err := r.s.db(ctx).Exec(ctx, `UPDATE background_jobs SET status=$3,run_at=$4,last_error=$5,locked_until=NULL,updated_at=$6 WHERE id=$1 AND attempts=$2 AND status='running'`, j.ID, j.Attempts, j.Status, j.RunAt, j.LastError, at)
	if err == nil && tag.RowsAffected() == 0 {
		return domain.ErrConflict
	}
	return mapError(err)
}
