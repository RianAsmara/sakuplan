#!/usr/bin/env bash
# Database dump, checked and kept 14 days on the server. Runs before every deploy and nightly from cron:
#   30 3 * * *  $HOME/sakuplan/deploy/staging/scripts/backup-db.sh >> $HOME/sakuplan-backup.log 2>&1
# Dumps hold personal financial data. There is no off-host copy: losing the VPS loses them too (README, Backups).
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
dir="${BACKUP_DIR:-$HOME/sakuplan-backups}"
mkdir -p "$dir" && chmod 700 "$dir"
file="$dir/sakuplan-$(date -u +%Y%m%dT%H%M%SZ).dump"
trap 'rm -f "$file.partial"' EXIT
docker compose exec -T postgres pg_dump -U sakuplan_admin -d sakuplan -Fc --no-owner < /dev/null > "$file.partial"
docker compose exec -T postgres pg_restore --list < "$file.partial" > /dev/null   # a truncated dump fails here
mv "$file.partial" "$file"
find "$dir" -name 'sakuplan-*.dump' -mtime +14 -delete
echo "$(date -u +%FT%TZ) backup ok: $file ($(du -h "$file" | cut -f1))"
