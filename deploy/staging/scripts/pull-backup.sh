#!/usr/bin/env bash
# Copy the newest database backup from the VPS to this laptop, encrypted. Runs on the laptop, daily from a systemd timer.
#   bash deploy/staging/scripts/pull-backup.sh              # copy now
#   bash deploy/staging/scripts/pull-backup.sh --install    # copy now, and every day from now on
# The dump is encrypted while it arrives: it is never on the laptop's disk in readable form.
# The password is ~/.sakuplan-keys/backup.password. Without it the copies cannot be read: keep it in a password manager too.
# Copies are kept 14 days, like on the server, so erased accounts also disappear from here.
set -euo pipefail
umask 077
host="${SAKUPLAN_HOST:-noto-staging}"
dir="${SAKUPLAN_BACKUPS:-$HOME/.local/share/sakuplan-backups}"
password="$HOME/.sakuplan-keys/backup.password"
unit="$HOME/.config/systemd/user/sakuplan-backup"
fail() { echo "FAILED: $*" >&2; exit 1; }

mkdir -p "$dir" "$(dirname "$password")"
if [ ! -s "$password" ]; then
  # A new password would make the copies that exist unreadable.
  [ -z "$(find "$dir" -name '*.gpg' -print -quit)" ] || fail "$password is missing, but there are copies made with it"
  openssl rand -base64 33 > "$password"
fi

tmp="$(mktemp -d "$dir/.partial.XXXXXX")"
trap 'rm -rf "$tmp"' EXIT
crypt() { gpg --batch --quiet --no-symkey-cache --pinentry-mode loopback --passphrase-file "$password" "$@"; }

# The first line is the checksum and the name, the rest is the dump.
ssh -T -o BatchMode=yes -o ConnectTimeout=20 "$host" 'set -e; cd ~/sakuplan-backups
  file="$(ls sakuplan-*.dump | sort | tail -n 1)"; sha256sum "$file"; cat "$file"' |
  { IFS= read -r line && printf '%s\n' "$line" > "$tmp/sum" && crypt --symmetric --cipher-algo AES256 -o "$tmp/dump.gpg"; }
read -r sum name < "$tmp/sum"
[[ "$name" =~ ^sakuplan-([0-9]{8})T([0-9]{2})([0-9]{2})[0-9]{2}Z\.dump$ ]] || fail "unexpected file name from the server"
[ "$(crypt --decrypt "$tmp/dump.gpg" | sha256sum | cut -d' ' -f1)" = "$sum" ] || fail "the copy differs from the file on the server"
mv "$tmp/dump.gpg" "$dir/$name.gpg"

# Reached only with a good new copy: when copying keeps failing, the old copies stay.
made="$(date -ud "${BASH_REMATCH[1]} ${BASH_REMATCH[2]}:${BASH_REMATCH[3]}" +%s)"
[ $(($(date +%s) - made)) -lt $((48 * 3600)) ] || fail "the newest backup on the server is older than two days: $name"
find "$dir" -name 'sakuplan-*.dump.gpg' -mtime +14 -delete
echo "copied and checked: $dir/$name.gpg"

[ "${1:-}" = "--install" ] || exit 0
# Installed as a copy, so it does not depend on the branch that is checked out.
install -Dm700 "$0" "$HOME/.local/bin/sakuplan-pull-backup"
mkdir -p "$(dirname "$unit")"
cat > "$unit.service" <<'U'
[Unit]
Description=Copy the SakuPlan database backup from the server
OnFailure=sakuplan-backup-failed.service
StartLimitIntervalSec=6h
StartLimitBurst=6

[Service]
Type=oneshot
ExecStart=%h/.local/bin/sakuplan-pull-backup
TimeoutStartSec=5min
# The laptop may be offline just after it wakes up.
Restart=on-failure
RestartSec=10min
U
cat > "$unit-failed.service" <<'U'
[Unit]
Description=Tell that the SakuPlan backup was not copied

[Service]
Type=oneshot
ExecStart=/usr/bin/notify-send -u critical "Cadangan SakuPlan gagal disalin" "Lihat: journalctl --user -u sakuplan-backup"
U
cat > "$unit.timer" <<'U'
[Unit]
Description=Daily copy of the SakuPlan database backup

[Timer]
OnCalendar=*-*-* 09:00
# Catches up when the laptop was off at that time.
Persistent=true

[Install]
WantedBy=timers.target
U
systemctl --user daemon-reload
systemctl --user enable --now sakuplan-backup.timer
