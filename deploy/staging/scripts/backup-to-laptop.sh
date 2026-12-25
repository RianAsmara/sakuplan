#!/usr/bin/env bash
# Back up the databases on the VPS (SakuPlan and Noto) to this laptop, encrypted. Runs on the laptop, daily from a systemd timer.
#   bash deploy/staging/scripts/backup-to-laptop.sh              # both, now
#   bash deploy/staging/scripts/backup-to-laptop.sh noto         # one of them
#   bash deploy/staging/scripts/backup-to-laptop.sh --install    # both now, and every day from now on
# Copies: ~/backup-database/<app>/, kept 14 days, so that erased accounts also disappear from here.
# A dump is encrypted while it arrives: it is never on the laptop's disk in readable form.
# The password is ~/.sakuplan-keys/backup.password. Without it the copies cannot be read: keep it in a password manager too.
set -euo pipefail
umask 077
apps=(sakuplan noto)
host="${BACKUP_HOST:-noto-staging}"
root="${BACKUP_ROOT:-$HOME/backup-database}"
password="$HOME/.sakuplan-keys/backup.password"
units="$HOME/.config/systemd/user"
fail() { echo "FAILED: $*" >&2; exit 1; }
crypt() { gpg --batch --quiet --no-symkey-cache --pinentry-mode loopback --passphrase-file "$password" "$@"; }

mkdir -p "$root" "$(dirname "$password")"
if [ ! -s "$password" ]; then
  # A new password would make the copies that exist unreadable.
  [ -z "$(find "$root" -name '*.gpg' -print -quit)" ] || fail "$password is missing, but there are copies made with it"
  openssl rand -base64 33 > "$password"
fi

backup() {
  local app="$1" dir="$root/$1" sum file
  mkdir -p "$dir"
  tmp="$(mktemp -d "$dir/.partial.XXXXXX")"
  trap 'rm -rf "$tmp"' EXIT
  # On the server: dump, check that it is complete, then send its checksum on the first line and the dump after it.
  ssh -T -o BatchMode=yes -o ConnectTimeout=20 "$host" "app=$app bash -s" <<'R' |
set -euo pipefail
umask 077
dump="$(mktemp)"
trap 'rm -f "$dump"' EXIT
db="$app-staging-postgres-1"
docker exec "$db" sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc --no-owner' < /dev/null > "$dump"
docker exec -i "$db" pg_restore --list < "$dump" > /dev/null
sha256sum < "$dump" | cut -d' ' -f1
cat "$dump"
R
    { IFS= read -r sum && printf '%s' "$sum" > "$tmp/sum" && crypt --symmetric --cipher-algo AES256 -o "$tmp/dump.gpg"; }
  [ "$(crypt --decrypt "$tmp/dump.gpg" | sha256sum | cut -d' ' -f1)" = "$(cat "$tmp/sum")" ] || fail "$app: the copy differs from the dump on the server"
  file="$dir/$app-$(date +%Y-%m-%d_%H%M%S).dump.gpg"
  mv "$tmp/dump.gpg" "$file"
  # Reached only with a good new copy: while backups fail, the old copies stay.
  find "$dir" -name "$app-*.dump.gpg" -mtime +14 -delete
  echo "backed up and checked: $file"
}

case "${1:-}" in
  sakuplan | noto) backup "$1"; exit ;;
  "" | --install) ;;
  *) fail "unknown argument: $1" ;;
esac

# Each in a process of its own: a failure of one does not stop the other.
failed=()
for app in "${apps[@]}"; do bash "$0" "$app" || failed+=("$app"); done
[ ${#failed[@]} -eq 0 ] || fail "no backup of: ${failed[*]}"
[ "${1:-}" = "--install" ] || exit 0

# Installed as a copy, so it does not depend on the branch that is checked out.
install -Dm700 "$0" "$HOME/.local/bin/database-backup"
mkdir -p "$units"
cat > "$units/database-backup.service" <<'U'
[Unit]
Description=Back up the SakuPlan and Noto databases to this laptop
OnFailure=database-backup-failed.service
StartLimitIntervalSec=6h
StartLimitBurst=6

[Service]
Type=oneshot
ExecStart=%h/.local/bin/database-backup
TimeoutStartSec=10min
# The laptop may be offline just after it wakes up.
Restart=on-failure
RestartSec=10min
U
cat > "$units/database-backup-failed.service" <<'U'
[Unit]
Description=Tell that the database backup failed

[Service]
Type=oneshot
ExecStart=/usr/bin/notify-send -u critical "Cadangan database gagal" "Lihat: journalctl --user -u database-backup"
U
cat > "$units/database-backup.timer" <<'U'
[Unit]
Description=Daily backup of the SakuPlan and Noto databases

[Timer]
OnCalendar=*-*-* 09:00
# Catches up when the laptop was off at that time.
Persistent=true

[Install]
WantedBy=timers.target
U
systemctl --user daemon-reload
systemctl --user enable --now database-backup.timer
