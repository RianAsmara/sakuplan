-- Part of scripts/restore-db.sh: brings the accounts of a restored dump in line with the live database it replaces.
-- live_users and live_deletions hold the live state. An account that is only in the dump was removed since: it is
-- deleted again.
UPDATE users u SET status = CASE WHEN l.status = 'deleted' THEN 'deletion_pending' ELSE l.status END, role = l.role, ai_consent = l.ai_consent,
       password_hash = l.password_hash, ai_consent_version = l.ai_consent_version, ai_consent_at = l.ai_consent_at, updated_at = now()
FROM live_users l
WHERE l.id = u.id AND u.status <> 'deleted';
UPDATE users u SET status = 'deletion_pending', updated_at = now()
WHERE u.status <> 'deleted' AND NOT EXISTS (SELECT FROM live_users l WHERE l.id = u.id);
-- The purge job, with the live due date; due now when the live account was already purged.
INSERT INTO background_jobs (id, kind, dedupe_key, payload, status, max_attempts, run_at, created_at, updated_at)
SELECT gen_random_uuid(), 'account_deletion', 'account_deletion:' || u.id, jsonb_build_object('user_id', u.id), 'queued',
       COALESCE(d.max_attempts, 10), COALESCE(CASE WHEN l.status = 'deletion_pending' THEN d.run_at END, now()), now(), now()
FROM users u LEFT JOIN live_users l ON l.id = u.id LEFT JOIN live_deletions d ON d.user_id = u.id
WHERE u.status = 'deletion_pending'
ON CONFLICT (dedupe_key) DO UPDATE SET status = 'queued', attempts = 0, locked_until = NULL, last_error = '',
       run_at = EXCLUDED.run_at, updated_at = now();
UPDATE refresh_sessions SET revoked_at = now() WHERE revoked_at IS NULL;
