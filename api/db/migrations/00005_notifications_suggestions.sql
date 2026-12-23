-- +goose Up
CREATE TYPE notification_type AS ENUM ('bill_reminder','budget_80','budget_exceeded','daily_spending','goal_behind','weekly_summary');
CREATE TYPE suggestion_kind AS ENUM ('new','update');
CREATE TYPE suggestion_reason AS ENUM ('SPENDING_ABOVE_ALLOCATION','SPENDING_WITHOUT_ALLOCATION','SPENDING_BELOW_ALLOCATION');
CREATE TYPE suggestion_status AS ENUM ('pending','applied','dismissed','superseded');

ALTER TABLE users
    ADD COLUMN ai_consent_version text NOT NULL DEFAULT '',
    ADD COLUMN ai_consent_at timestamptz NULL;

CREATE TABLE notification_preferences (
    user_id uuid PRIMARY KEY REFERENCES users(id),
    bill_reminder boolean NOT NULL,
    budget_80 boolean NOT NULL,
    budget_exceeded boolean NOT NULL,
    daily_spending boolean NOT NULL,
    goal_behind boolean NOT NULL,
    weekly_summary boolean NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE TABLE notifications (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id),
    type notification_type NOT NULL,
    message text NOT NULL,
    dedupe_key text NOT NULL,
    read_at timestamptz NULL,
    created_at timestamptz NOT NULL,
    UNIQUE(user_id, dedupe_key)
);
CREATE INDEX notifications_user_time_idx ON notifications(user_id, created_at DESC, id DESC);
CREATE INDEX notifications_unread_idx ON notifications(user_id) WHERE read_at IS NULL;

CREATE TABLE budget_suggestions (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id),
    budget_period_id uuid NOT NULL REFERENCES budget_periods(id) ON DELETE CASCADE,
    category_id uuid NOT NULL REFERENCES categories(id),
    kind suggestion_kind NOT NULL,
    reason_code suggestion_reason NOT NULL,
    average_amount bigint NOT NULL CHECK (average_amount >= 0),
    current_amount bigint NOT NULL CHECK (current_amount >= 0),
    suggested_amount bigint NOT NULL CHECK (suggested_amount >= 0),
    status suggestion_status NOT NULL,
    -- AI-written text only. Empty means the template is shown.
    ai_explanation text NOT NULL DEFAULT '',
    ai_attempted_at timestamptz NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    UNIQUE(budget_period_id, category_id, suggested_amount)
);
CREATE INDEX budget_suggestions_pending_idx ON budget_suggestions(user_id) WHERE status = 'pending';

CREATE TABLE ai_usage (
    user_id uuid NOT NULL REFERENCES users(id),
    usage_date date NOT NULL,
    calls integer NOT NULL CHECK (calls > 0),
    PRIMARY KEY (user_id, usage_date)
);

-- +goose Down
DROP TABLE ai_usage;
DROP TABLE budget_suggestions;
DROP TABLE notifications;
DROP TABLE notification_preferences;
ALTER TABLE users
    DROP COLUMN ai_consent_version,
    DROP COLUMN ai_consent_at;
DROP TYPE suggestion_status;
DROP TYPE suggestion_reason;
DROP TYPE suggestion_kind;
DROP TYPE notification_type;
