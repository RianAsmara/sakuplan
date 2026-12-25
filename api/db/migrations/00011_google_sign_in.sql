-- +goose Up
-- The `sub` of the Google account that may sign in. A user who registered with Google has an empty password_hash.
ALTER TABLE users ADD COLUMN google_subject text CONSTRAINT users_google_subject_check CHECK (google_subject <> '');
CREATE UNIQUE INDEX users_google_subject_key ON users (google_subject);

-- +goose Down
-- Users without a password cannot sign in any more until the operator sets one.
ALTER TABLE users DROP COLUMN google_subject;
