-- +goose Up
-- Everyone who is here already knows the app: they may start the onboarding, but
-- are not sent to it.
ALTER TABLE users ADD COLUMN onboarding_status text NOT NULL DEFAULT 'skipped'
        CHECK (onboarding_status IN ('pending', 'skipped', 'completed')),
    -- The request that completed it, to recognise a retry.
    ADD COLUMN onboarding_key text NOT NULL DEFAULT '',
    ADD COLUMN onboarding_request_hash text NOT NULL DEFAULT '';
ALTER TABLE users ALTER COLUMN onboarding_status SET DEFAULT 'pending';

INSERT INTO categories(id,user_id,name,kind,icon,is_default,created_at,updated_at) VALUES
('00000000-0000-4000-8000-000000000108',NULL,'Anak','expense','baby',true,now(),now()),
('00000000-0000-4000-8000-000000000109',NULL,'Keluarga','expense','users',true,now(),now()),
('00000000-0000-4000-8000-000000000110',NULL,'Cicilan','expense','receipt',true,now(),now())
ON CONFLICT (id) DO UPDATE SET archived_at=NULL;

-- +goose Down
-- They may be in use, so they are hidden and not deleted.
UPDATE categories SET archived_at=now() WHERE id IN
('00000000-0000-4000-8000-000000000108','00000000-0000-4000-8000-000000000109','00000000-0000-4000-8000-000000000110');
ALTER TABLE users DROP COLUMN onboarding_request_hash;
ALTER TABLE users DROP COLUMN onboarding_key;
ALTER TABLE users DROP COLUMN onboarding_status;
