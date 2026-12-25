-- +goose Up
-- NULL means the first due date on or after the day the bill was added, which is
-- what every bill meant so far.
ALTER TABLE recurring_bills ADD COLUMN first_due_date date NULL;

-- The user's calendar day from which a goal asks for its commitment. Existing
-- goals ask from the day they were created. Go accepts zone names PostgreSQL
-- does not know; those fall back to the default zone.
ALTER TABLE saving_goals ADD COLUMN commitment_starts_on date NULL;
UPDATE saving_goals g SET commitment_starts_on=(g.created_at AT TIME ZONE COALESCE(z.name,'Asia/Jakarta'))::date
FROM users u LEFT JOIN pg_timezone_names z ON z.name=u.timezone
WHERE u.id=g.user_id;
-- The default is only for app versions that do not know the column yet. The
-- server's day is at most a day off, and the app always sends the user's.
ALTER TABLE saving_goals ALTER COLUMN commitment_starts_on SET DEFAULT CURRENT_DATE,
    ALTER COLUMN commitment_starts_on SET NOT NULL;

-- The user's calendar day on which the buffer was released. It holds until the
-- next payday after it.
ALTER TABLE users ADD COLUMN buffer_released_on date NULL;

-- +goose Down
ALTER TABLE users DROP COLUMN buffer_released_on;
ALTER TABLE saving_goals DROP COLUMN commitment_starts_on;
ALTER TABLE recurring_bills DROP COLUMN first_due_date;
