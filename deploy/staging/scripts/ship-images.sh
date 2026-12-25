#!/usr/bin/env bash
# Build the committed code (HEAD) on the laptop and run it on the VPS. No build and no Git credential on the server.
#   bash deploy/staging/scripts/ship-images.sh [ssh-alias]     # default: noto-staging (the shared VPS)
# Uncommitted changes are never shipped: everything comes from `git archive HEAD`.
set -euo pipefail
host="${1:-noto-staging}"
cd "$(git rev-parse --show-toplevel)"
version="$(git rev-parse --short HEAD)"
tmp="$(mktemp -d)"
# One shared connection: the firewall limits new SSH connections (6 per 30 s).
trap 'ssh -O exit "$host" 2>/dev/null || true; rm -rf "$tmp"' EXIT
ssh() { command ssh -o BatchMode=yes -o ControlMaster=auto -o ControlPath="$tmp/s" -o ControlPersist=120 "$@"; }

echo "== build $version (linux/amd64)"
mkdir "$tmp/src" && git archive HEAD api | tar -xf - -C "$tmp/src"
docker build -q --platform linux/amd64 -t sakuplan-api:staging -t "sakuplan-api:$version" "$tmp/src/api"

echo "== copy deploy files"
git archive HEAD deploy/staging | ssh "$host" "mkdir -p sakuplan/public && cd sakuplan && tar -xf - && echo $version > DEPLOYED_FROM"
ssh "$host" 'cd sakuplan/deploy/staging && bash scripts/gen-secrets.sh && { test -e tls/public/ca.crt || bash scripts/gen-internal-tls.sh; }'

echo "== ship image"
docker save sakuplan-api:staging "sakuplan-api:$version" | gzip -1 | ssh "$host" 'gunzip | docker load'

echo "== back up, migrate, start"
ssh "$host" 'cd sakuplan/deploy/staging && set -e
  if docker compose ps --status running --services 2>/dev/null | grep -qx postgres; then bash scripts/backup-db.sh; fi
  docker compose up -d --remove-orphans --wait --wait-timeout 90 postgres sakuplan-api worker sakuplan-web
  docker compose ps -a --format "{{.Service}}\t{{.Status}}"'
echo "shipped $version: now run the README checks"
