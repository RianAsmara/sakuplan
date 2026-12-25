#!/usr/bin/env bash
# Fills the generated secrets of .env and keeps values that are already set. Never prints a value.
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
[[ -f .env ]] || cp .env.example .env
chmod 600 .env
for key in POSTGRES_PASSWORD SAKUPLAN_MIGRATOR_DB_PASSWORD SAKUPLAN_APP_DB_PASSWORD JWT_SECRET; do
  if grep -qE "^${key}=.+" .env; then echo "kept       $key"; continue; fi
  value="$(openssl rand -hex 32)" # hex: safe inside the database URLs
  # printf is a shell builtin: the value never appears in a process list.
  { grep -vE "^${key}=" .env || true; printf '%s=%s\n' "$key" "$value"; } > .env.tmp
  mv .env.tmp .env
  echo "generated  $key"
done
