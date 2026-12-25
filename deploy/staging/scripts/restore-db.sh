#!/usr/bin/env bash
# Restore a dump made by backup-db.sh. The current database is kept under another name, so this can be undone.
#   bash scripts/restore-db.sh <file.dump>
# Rows written after the dump are not in it. The refresh tokens it holds are ended: everybody signs in again.
set -euo pipefail
cd "$(dirname "$0")/.."
file="$(realpath "${1:?usage: restore-db.sh <file.dump>}")"
kept="sakuplan_before_$(date -u +%Y%m%d%H%M%S)"
sql() { docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U sakuplan_admin -d "$1" -Atc "$2"; }
docker compose exec -T postgres pg_restore --list < "$file" > /dev/null
docker compose stop sakuplan-api worker
sql postgres "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = 'sakuplan'" > /dev/null
sql postgres "ALTER DATABASE sakuplan RENAME TO $kept" > /dev/null
sql postgres "CREATE DATABASE sakuplan" > /dev/null
docker compose run --rm db-init
docker compose exec -T postgres pg_restore -U sakuplan_admin -d sakuplan --no-owner --role=sakuplan_migrator --exit-on-error < "$file"
sql sakuplan "UPDATE refresh_sessions SET revoked_at = now() WHERE revoked_at IS NULL" > /dev/null
docker compose up -d --wait --wait-timeout 90 sakuplan-api worker
echo "restored $(basename "$file"). The previous database is kept as $kept; drop it by hand when it is no longer needed."
