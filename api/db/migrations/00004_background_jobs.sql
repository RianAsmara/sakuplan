-- +goose Up
CREATE TYPE job_status AS ENUM ('queued','running','succeeded','failed');

CREATE TABLE background_jobs (
    id uuid PRIMARY KEY,
    kind text NOT NULL,
    dedupe_key text NOT NULL UNIQUE,
    payload jsonb NOT NULL DEFAULT '{}'::jsonb,
    status job_status NOT NULL DEFAULT 'queued',
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    max_attempts integer NOT NULL CHECK (max_attempts > 0),
    run_at timestamptz NOT NULL,
    locked_until timestamptz NULL,
    last_error text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CHECK ((status = 'running') = (locked_until IS NOT NULL))
);
CREATE INDEX background_jobs_pending_idx ON background_jobs(run_at) WHERE status IN ('queued','running');

-- Deleting a user's rows makes Postgres look up references to each of them.
-- Without these indexes every deleted transaction costs three full table scans.
CREATE INDEX transaction_entries_transaction_idx ON transaction_entries(transaction_id);
CREATE INDEX financial_transactions_reverses_idx ON financial_transactions(reverses_id) WHERE reverses_id IS NOT NULL;
CREATE INDEX financial_transactions_reversed_by_idx ON financial_transactions(reversed_by_id) WHERE reversed_by_id IS NOT NULL;
CREATE INDEX refresh_sessions_replaced_by_idx ON refresh_sessions(replaced_by_id) WHERE replaced_by_id IS NOT NULL;

-- +goose Down
DROP INDEX refresh_sessions_replaced_by_idx;
DROP INDEX financial_transactions_reversed_by_idx;
DROP INDEX financial_transactions_reverses_idx;
DROP INDEX transaction_entries_transaction_idx;
DROP TABLE background_jobs;
DROP TYPE job_status;
