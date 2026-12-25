#!/usr/bin/env bash
# Restore a dump made by backup-db.sh. The dump is prepared in a separate database and takes the place of the live one
# only when every step succeeded; the old database is kept under another name, so this can be undone.
#   bash scripts/restore-db.sh <file.dump>
# Rows written after the dump are not in it, with these exceptions, which a restore must not undo (sql/restore-reconcile.sql):
# passwords, deletions, suspensions, roles and AI consent are taken from the live database. Everybody signs in again.
set -euo pipefail
cd "$(dirname "$0")/.."
file="$(realpath "${1:?usage: restore-db.sh <file.dump>}")"
stamp="$(date -u +%Y%m%d%H%M%S)"
new="sakuplan_restoring_$stamp"
kept="sakuplan_before_$stamp"
pg() { docker compose exec -T postgres "$@"; }
sql() { pg psql -v ON_ERROR_STOP=1 -U sakuplan_admin -d "$1" -Atc "$2" < /dev/null; }

pg pg_restore --list < "$file" > /dev/null
# No writes from here on: the live accounts must not change while they are compared.
docker compose stop sakuplan-api worker
trap 'echo "FAILED: the live database was not replaced. Start it again with: docker compose up -d --wait sakuplan-api worker" >&2' ERR
sql postgres "CREATE DATABASE $new" > /dev/null
docker compose run --rm db-init -d "$new"
pg pg_restore -U sakuplan_admin -d "$new" --no-owner --role=sakuplan_migrator --exit-on-error < "$file"
{ echo "BEGIN; CREATE TEMP TABLE live_users (id uuid, password_hash text, status user_status, role user_role, ai_consent boolean, ai_consent_version text, ai_consent_at timestamptz);"
  echo "COPY live_users FROM stdin;"
  sql sakuplan "COPY (SELECT id, password_hash, status, role, ai_consent, ai_consent_version, ai_consent_at FROM users) TO STDOUT"
  echo '\.'
  echo "CREATE TEMP TABLE live_deletions (user_id uuid, max_attempts int, run_at timestamptz);"
  echo "COPY live_deletions FROM stdin;"
  sql sakuplan "COPY (SELECT payload->>'user_id', max_attempts, run_at FROM background_jobs WHERE kind = 'account_deletion') TO STDOUT"
  echo '\.'
  cat sql/restore-reconcile.sql
  echo "COMMIT;"; } | pg psql -v ON_ERROR_STOP=1 -q -U sakuplan_admin -d "$new"
sql postgres "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname IN ('sakuplan', '$new')" > /dev/null
sql postgres "BEGIN; ALTER DATABASE sakuplan RENAME TO $kept; ALTER DATABASE $new RENAME TO sakuplan; COMMIT" > /dev/null
trap - ERR
# Migrates first when the dump is older than the running version.
docker compose up -d --wait --wait-timeout 90 sakuplan-api worker
echo "restored $(basename "$file"). The previous database is kept as $kept; drop it by hand when it is no longer needed."
