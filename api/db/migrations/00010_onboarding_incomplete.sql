-- +goose Up
-- A plan stored without a budget, because an answer was missing. It can be completed.
ALTER TABLE users DROP CONSTRAINT users_onboarding_status_check;
ALTER TABLE users ADD CONSTRAINT users_onboarding_status_check
    CHECK (onboarding_status IN ('pending', 'skipped', 'incomplete', 'completed'));

-- +goose Down
UPDATE users SET onboarding_status='skipped' WHERE onboarding_status='incomplete';
ALTER TABLE users DROP CONSTRAINT users_onboarding_status_check;
ALTER TABLE users ADD CONSTRAINT users_onboarding_status_check
    CHECK (onboarding_status IN ('pending', 'skipped', 'completed'));
