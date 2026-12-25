#!/usr/bin/env bash
# Certificate for Postgres inside the server, signed by a private CA that is valid only for `postgres` and localhost.
# Run once on the server; --force issues a new CA and certificate (825 days), then: docker compose up -d --force-recreate
# The CA key is deleted at the end: a new certificate means a new CA.
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ -e tls/public/ca.crt && "${1:-}" != "--force" ]]; then echo "tls/ already exists; pass --force to issue a new one" >&2; exit 1; fi
umask 077
new="$(mktemp -d ./tls.new.XXXXXX)"
trap 'rm -rf "$new"' EXIT
mkdir -p "$new/public" "$new/postgres"
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 3650 -subj "/CN=SakuPlan staging internal CA" \
  -keyout "$new/ca.key" -out "$new/public/ca.crt" \
  -addext "basicConstraints=critical,CA:TRUE,pathlen:0" -addext "keyUsage=critical,keyCertSign,cRLSign" \
  -addext "nameConstraints=critical,permitted;DNS:postgres,permitted;DNS:localhost,permitted;IP:127.0.0.1/255.255.255.255" 2>/dev/null
openssl req -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -subj "/CN=postgres" \
  -keyout "$new/postgres/server.key" -out "$new/server.csr" 2>/dev/null
openssl x509 -req -in "$new/server.csr" -CA "$new/public/ca.crt" -CAkey "$new/ca.key" -set_serial "0x$(openssl rand -hex 16)" \
  -days 825 -out "$new/postgres/server.crt" \
  -extfile <(printf 'subjectAltName=DNS:postgres,DNS:localhost,IP:127.0.0.1\nextendedKeyUsage=serverAuth\nkeyUsage=critical,digitalSignature\nbasicConstraints=critical,CA:FALSE\n') 2>/dev/null
openssl verify -CAfile "$new/public/ca.crt" "$new/postgres/server.crt"
rm "$new/ca.key" "$new/server.csr"
chmod 755 "$new" "$new/public" && chmod 644 "$new/public/ca.crt"
[[ -e tls ]] && mv tls "tls.old.$(date +%s)"
mv "$new" tls
