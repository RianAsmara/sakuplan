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

Before every deploy, and nightly from cron, to `~deploy/sakuplan-backups` (kept 14 days).

The laptop also makes its own backup of this database **and Noto's** every day at 09:00, or when it is next on: encrypted, compared
with the server's checksum, kept 14 days in `~/backup-database/sakuplan` and `~/backup-database/noto`. A desktop message appears
when it keeps failing. Set it up again with `bash deploy/staging/scripts/backup-to-laptop.sh --install`; run that also after changing
the script. The password is `~/.sakuplan-keys/backup.password`: **without it the copies cannot be read**, so keep it in a password
manager as well.

To restore from a copy when the server's own backups are gone, decrypt it straight to the server:

```bash
gpg --batch --pinentry-mode loopback --passphrase-file ~/.sakuplan-keys/backup.password -d <copy>.dump.gpg |
  ssh noto-staging 'umask 077; cat > ~/sakuplan-backups/from-laptop.dump'
```

For Noto write it to a private folder and follow "Backups and restore" in Noto's own runbook.

Restore with `scripts/restore-db.sh <file.dump>`:
it prepares the dump in a separate database, takes passwords, deletions, suspensions, roles and AI consent over from the live one,
then swaps them and keeps the previous database under another name.
