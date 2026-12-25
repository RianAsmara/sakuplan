#!/usr/bin/env bash
# Runs on the server: puts the API behind the shared Caddy of the Noto stack, at SAKUPLAN_DOMAIN from .env.
# Needs the DNS A record (Let's Encrypt checks it) and a Noto stack that imports /etc/caddy/sites/*.caddy.
# An invalid file is taken back before Caddy reloads, so Noto keeps running.
set -euo pipefail
cd "$(dirname "$0")/.."
noto="${NOTO_STACK:-/opt/noto/deploy/staging}"
domain="$(grep -E '^SAKUPLAN_DOMAIN=' .env | cut -d= -f2-)"
[[ "$domain" =~ ^[a-z0-9.-]+\.[a-z]+$ ]] || { echo "set SAKUPLAN_DOMAIN in .env first" >&2; exit 1; }
[[ -d "$noto/sites" ]] || { echo "the Noto stack has no sites/ folder yet (README, Publish)" >&2; exit 1; }
site="$noto/sites/sakuplan.caddy"
[[ -e "$site" ]] && cp "$site" sakuplan.caddy.previous
sed "s/@DOMAIN@/$domain/" site.caddy.template > "$site"
cd "$noto"
if ! docker compose exec -T caddy caddy validate --config /etc/caddy/Caddyfile > /dev/null 2>&1; then
  if [[ -e "$OLDPWD/sakuplan.caddy.previous" ]]; then cp "$OLDPWD/sakuplan.caddy.previous" "$site"; else unlink "$site"; fi
  echo "Caddy rejected the site file; nothing was changed" >&2; exit 1
fi
docker compose exec -T caddy caddy reload --config /etc/caddy/Caddyfile
echo "published"
