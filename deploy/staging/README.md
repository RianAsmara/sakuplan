# SakuPlan staging: runbook

Same pattern as Noto staging, on the same VPS: images are built on the laptop, shipped over SSH and run with Docker
Compose behind Caddy. For any server change follow the `noto-devops` skill in the Noto repository. The server's
address and the domain stay out of git (`~/.ssh/config` and the server's `.env`).

```
Internet ──443──▶ Caddy (Noto stack) ──▶ network noto-staging_sites ─▶ sakuplan-api :8080 ─┐
                                          network sakuplan-staging_data: worker, migrate ──┴▶ postgres (TLS only)
```

- Folder on the server: `~deploy/sakuplan`. This stack publishes no ports.
- `sakuplan_migrator` owns the schema; the API and worker use `sakuplan_app`, which can only read and write rows.
- Memory limits: Postgres 256 MB, API 384 MB, worker 128 MB.
- `sakuplan-web` serves `~deploy/sakuplan/public`: the download page (`/unduh/`) and signed app updates (`/app/`).
- The stack uses Noto's `sites` network, which only Noto's Caddy shares. While SakuPlan runs, `docker compose down` in Noto cannot remove that network;
  stop SakuPlan first. If Noto's network is recreated, run the deploy below again.

## Deploy or update

```bash
bash deploy/staging/scripts/ship-images.sh      # on the laptop; ships HEAD, never uncommitted changes
```

It builds the image, creates missing secrets and the internal certificate on the server, backs up the database,
migrates and restarts. For AI wording, type `SUMOPOD_API_KEY` into `.env` on the server yourself, then
`docker compose up -d`.

## Publish

1. DNS: an A record for the hostname to the VPS (no AAAA). Set `SAKUPLAN_DOMAIN` in the server's `.env`.
2. Noto's Caddy must import `/etc/caddy/sites/*.caddy` from its `sites/` folder.
3. On the server: `bash scripts/publish-site.sh`. It checks the file before reloading Caddy.

## Verify

```bash
ssh noto-staging 'cd sakuplan/deploy/staging && docker compose ps -a'       # healthy; db-init and migrate exited 0
python3 deploy/staging/scripts/smoke.py https://<domain>                     # every line ok
nc -zv <vps-ip> 5432 8080                                                    # refused or timed out
```

`smoke.py` creates an account at example.test and asks for its deletion; the worker removes it after 30 days.

## Forgotten password

The app has no reset yet. After checking who is asking, run in your own terminal (it asks for the new password, ends
the user's sessions and leaves an audit event):

```bash
ssh -t noto-staging bash sakuplan/deploy/staging/scripts/set-password.sh <email>
```

## Roll back

`docker tag sakuplan-api:<previous-commit> sakuplan-api:staging && docker compose up -d` on the server works only if
the newer migrations were additive. Otherwise also restore the backup made by the deploy.

## Backups

Before every deploy, and nightly from cron, to `~deploy/sakuplan-backups` (kept 14 days). There is **no off-host copy
yet**: losing the VPS loses the data and the backups. Restore with `scripts/restore-db.sh <file.dump>`:
it prepares the dump in a separate database, takes passwords, deletions, suspensions, roles and AI consent over from the live one,
then swaps them and keeps the previous database under another name.
