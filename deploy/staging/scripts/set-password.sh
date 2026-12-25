#!/usr/bin/env bash
# Replaces a user's password and ends their sessions. Run it yourself, in a terminal; the password is not shown,
# not logged and not passed on a command line:
#   ssh -t noto-staging bash sakuplan/deploy/staging/scripts/set-password.sh <email>
set -euo pipefail
cd "$(dirname "$0")/.."
email="${1:?usage: set-password.sh <email>}"
[[ -t 0 ]] || { echo "run it in a terminal (ssh -t ...)" >&2; exit 1; }
read -r -s -p "Password baru (12-128 karakter): " one; echo
read -r -s -p "Ulangi: " two; echo
[[ "$one" == "$two" ]] || { echo "Tidak sama. Password belum diganti." >&2; exit 1; }
printf '%s\n' "$one" | docker compose run --rm -T --no-deps --entrypoint sakuplan-setpassword sakuplan-api "$email"
echo "Password sudah diganti. Semua sesi lama dikeluarkan."
