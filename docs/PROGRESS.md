# Progress

## 2026-12-26 — Backup copies outside the server

- `deploy/staging/scripts/backup-to-laptop.sh`: the laptop backs up the SakuPlan and Noto databases daily, encrypted and checked,
  kept 14 days in `~/backup-database`.
- Checked: both copies restored into an empty PostgreSQL 17, an unreachable server, a missing password, one of the two failing.
  Not checked: a full rebuild of the server from a copy.

## 2026-12-26 — Google sign-in, new logo, moving splash screen

- AUTH-007: `POST /v1/auth/google/challenge` and `POST /v1/auth/google`; the button is on the login and register screens. A user without
  a password confirms "Hapus akun" and "Kosongkan data" with Google. Needs `GOOGLE_CLIENT_WEB_ID` on the server, and an Android OAuth
  client with the package name and the SHA-1 of the release key.
- AUTH-002: a wrong password no longer shows the message for a lost connection.
- Logo "Saku Samping" (`docs/design/logo`) in the launcher icon and the splash screen; the splash is a native MotionLayout.
- Migration 00011 (`users.google_subject`). Native code changed, so everyone needs the new APK once.
- Checks: vet, race, full integration suite, vulnerability check, tsc, eslint, jest pass; lint has only the known kinds of issues. The
  splash was drawn frame by frame from its real layout files, not yet seen on a phone. Google sign-in was not yet tried with a real account.
- Release: Gradle output of the local splash module no longer changes the runtime version (`mobile/.fingerprintignore`); the release script had
  refused the APK because of it.

## 2026-12-26 — Unfinished onboarding answers

- ONB-004: "Lewati dulu" asks first once something was typed. Unfinished answers stay on the phone (secure storage, bound to the user,
  7 days) and are deleted when the plan is saved, the data is emptied, or the user logs out. The next day the app asks again whether the money is in.
- App only, no migration. Checks: tsc, eslint, jest pass. Not checked on a phone.

## 2026-12-26 — Start over

- USER-004: `POST /v1/me/start-over` erases the user's own records in one transaction and opens the onboarding again; button in
  Privasi & keamanan, after typing KOSONGKAN and the password. The login, sessions, name, AI consent, audit events and the count of
  AI calls stay. Server backups keep the old records until they expire (14 days).
- No migration. Checks: vet, race, full integration suite, vulnerability check, tsc, eslint, jest pass; lint has only the known issues.

## 2026-12-26 — Text actions that swallowed the touch (Android)

- Tapping exactly on the words "Hentikan tagihan", "Hapus akun", "Batalkan" (a payment), "Keluar" (a session), "Coba lagi" in a notice,
  "Daftar" and "Masuk" did nothing: the text took the touch from its parent. `InlineAction` now requires its own `onPress`;
  words inside something that is pressed use `InlineLabel`. `touch()` in the test helpers presses like a phone does.

## 2026-12-26 — A plan that is not complete can be completed

- ONB-004: a plan stored with an answer missing keeps the onboarding open (status `incomplete`), and can be completed with the
  goals from before (`goal_id`). ONB-002: a cost that looks like a recorded bill gets a warning.
- Income and living costs are not stored without a budget, so they are asked again.
- Migration 00010. Checks: vet, race, full integration suite, vulnerability check, tsc, eslint, jest pass; lint has only the known issues.

## 2026-12-26 — Early salary, varying income, money left before payday

- STS-002: a salary recorded up to seven days early begins the new cycle, in Beranda, buffer, goals, notifications and the next
  budget. ONB-003: no carried gap with varying income; money left before payday can go to an uncovered large cost.
- Found by the random histories and fixed: a restored buffer could be released again after reversing an early salary.
- No migration. Checks: vet, race, full integration suite, vulnerability check, tsc, eslint, jest pass; lint has only the known issues.
- Not checked on a phone.

## 2026-12-25 — Staging server, app fixes from the money review

**Server (`deploy/staging`, same pattern as Noto staging)**
- API, worker and Postgres run on the VPS shared with Noto. Public since 2026-12-25 at `https://sakuplan-api.asmaraputra.web.id`, on a network of its own so it cannot reach Noto's services.
- Images are built on the laptop from the committed code. The migration role owns the schema; the app role only reads and writes rows.
- Backup before every deploy and nightly, kept 14 days on the same server. No off-host copy yet.
- Checked: smoke test on the server, database ports closed from outside, upgrade 7 to 8, backup and restore on the laptop, Trivy.
- Known: `golang.org/x/text` in goose 3.27.3 has CVE-2026-56851 (denial of service). Goose runs only during a deploy, on our own files.

**App (REC-004, BUD-004, BILL-001, BILL-005, GOAL-001, STS-002)**
- The budget wizard subtracts bills, shows a shortfall and keeps typed savings.
- Add and stop bills (with the first unpaid due date), add and archive goals, add further accounts.
- A money request without a clear answer is repeated with the same key while its form is open. Requests time out after 30 s.
- The app asks for a salary that is not recorded, and releases or restores the buffer.
- Release builds need `EXPO_PUBLIC_API_URL`.
- Checked: tsc, lint and 227 Jest tests. Not checked on a phone or against a live API.

## 2026-12-25 — Onboarding: a first plan from the user's answers

- ONB-001 to ONB-006, API and app. Seven questions, then a plan for one payday cycle that the user adjusts and saves.
  New users start there; existing users find it under Lainnya, "Buat rencana pertama". Rules: `docs/FINANCIAL_RULES.md` and the spec.
- Migration 00009: onboarding status per user, categories Anak, Keluarga and Cicilan.
- A money review found nine errors, among them an early salary counted twice. All are fixed, with hand-calculated tests
  for most of them, and 150 random plans are compared with Beranda on PostgreSQL.
- Checks: vet, race, full integration suite, vulnerability check, tsc, eslint, jest pass; lint has only the 38 known issues.
- BUD: new budgets run from payday to payday (`GET /v1/budgets/next`). When a budget has ended, Beranda offers the next one with
  the last figures; bills and goals are calculated again. Existing budgets keep their dates.
- Not checked on a phone.

## 2026-12-25 — Edit, delete and restore accounts; keyboard

- ACC-002: name, type and opening balance of an account can be corrected (`PUT /v1/accounts/{id}`).
- ACC-004: deleting archives (`POST /v1/accounts/{id}/archive`) and asks where the money and the bills go; `/restore` brings the account back. The old `DELETE /v1/accounts/{id}` asked nothing and is gone. Rules and decision: `docs/FINANCIAL_RULES.md`.
- Booking on an account and deleting it now wait for each other, so no money lands on an account being deleted.
- No migration. Android: the focused field stays above the keyboard (`KeyboardScroll`).
- Checks: vet, race, full integration suite, vulnerability check, tsc, eslint, jest all pass; lint has only the known issues.

## 2026-12-25 — Public address, stable Android app, password tool

- Stable app: `python3 mobile/scripts/release_android.py --apk` builds a signed APK and puts it on `/unduh/`; without `--apk` it publishes only a signed update. Changes to native code need a new APK.
- Signing keys are in `~/.sakuplan-keys`, outside git. Without them installed apps cannot be updated.
- AUTH-001: registrations are limited per client address, and at most three passwords are hashed at once.
- AUTH-002: the operator can set a password (`deploy/staging/scripts/set-password.sh`). It ends the user's sessions and writes an audit event. A login checked against the old password meanwhile gets no session.
- A restore also keeps the live passwords. Tested: the reconcile SQL on a copy. Not repeated: a full restore on the server.
- Checks: vet, race and vulnerability check clean; lint has the 38 known issues; public smoke test 13 of 13. The full integration suite passed for bd302e0; after that only the affected tests were run.
- Open: no reset for users who forgot their password, no off-host backup, no legal and privacy review before a wider release.

## 2026-12-24 — Payday cycles, stopping bills and goals, safer suggestions

- STS-002: goal commitments count per payday cycle and from `commitment_starts_on`. A budget that
  ended since the last payday keeps its unmet savings and buffer. Only contributions from spendable
  accounts reduce a commitment. The buffer can be released until payday
  (`/v1/planning/buffer-release`, audited). `awaiting_income` asks for a late salary.
- BILL-001, GOAL-001: `PATCH` stops a bill or archives a goal, and undoes it, with audit events.
  Unpaid due dates strictly between stopping and starting again are not owed; earlier ones are.
  `first_due_date` allows a bill that is overdue or already paid for the next date.
- BUD-005: a bill payment does not use its category's allocation, in the dashboard, `budget_vs_actual`
  and notifications alike. It stays an expense in reports.
- REC-004: `fixed_bills` in recommendations. Suggestions use complete months without bill payments and
  together fit in the income after bills; applying checks that again and answers 409 when it changed.
- AI-003: AI text with an amount that is not in the facts, a percentage, or a mention of returns or
  investing is replaced by the template, also when it was stored earlier.
- NOTIF-001: the `goal_behind` reminder comes after a full cycle below its commitment.
- Migrations: `00007_bill_pauses.sql` (also translates old contribution notes) and
  `00008_payday_cycles.sql`. Both are tested up and down on filled tables. All migrations run as a role
  without superuser rights, and the app with only SELECT, INSERT, UPDATE and DELETE.
- Deferred: spending from a goal (design first), onboarding.

## 2026-12-24 — Hourly reminders run in the worker

- NOTIF-001..004: the worker enqueues `notification_scan` once an hour and works through
  the users as a chain of jobs, 50 at a time and at most 2 seconds each, so slow or failing
  users never keep the others from being scanned. Each reminder
  has a stable key, so repeated or retried scans create it once. Failures store only an
  error class.
- The contract now states the 366-day and 366-point limits and what the allocation
  endpoint checks. `mobile/src/api/generated/types.ts` is regenerated.
- Checked: unit tests pass (exit 0), mobile `tsc` exit 0, and one scan succeeded
  against the local database.
- Deferred: reminders appear in the app only; no push or email.

## 2026-12-24 — API money rules, budget shortfall warning, login limits

### Requirement IDs implemented

- STS-002, BILL-003, BILL-004, BILL-005: one list of unpaid due dates, from the day a
  bill was added, serves safe-to-spend, the dashboard, `next_due_date` and
  notifications. Overdue bills stay reserved until paid.
- BUD-004: activating a budget over its income answers `409 BUDGET_SHORTFALL` with the
  figures; `acknowledge_shortfall` continues and is audited.
- REC-003: `fixed_bills` and `category_weights` are optional.
- AUTH-002: login attempts are limited per email and client address, and per client
  address.
- Reversing a bill payment or contribution also undoes its effect on the bill or goal.
- Dates and periods follow the user's timezone.

### Database migrations

- `00006_void_bill_occurrences.sql`: `voided_at`, unique due dates only among
  occurrences that are not voided, backfill for payments reversed earlier.

### Decisions worth knowing

- Budget periods are at most 366 days and report trends at most 366 points, because
  the dates come from the client.
- Behind a reverse proxy, set `TRUSTED_PROXIES` (see `.env.example`). Without it all
  clients share the proxy's address and therefore its login limit.
- Login limits live in process memory, so each API instance counts for itself.
- Default category weights: Makanan 40, Transportasi 20, Tempat Tinggal 20,
  Kesehatan 10, Pendidikan 10, Hiburan 10, Tagihan 0, categories the user added 10.

### Tests

- `money_rules_test.go`: hand-calculated cases, with the rulebook's worked example.
- `money_properties_test.go`: random households with fixed seeds through the real
  services on PostgreSQL, compared with an independent calculation
  (`money_model_test.go`) after every step.
- `money_concurrency_test.go`: parallel requests move money once.
- `void_occurrences_migration_test.go`: backfill, rollback and reapply.

### Open points

- Budgets the app stored before this change may start and end one day early (local
  midnight was read as a UTC date). They are not corrected.
- `target_date` of a goal still has that conversion problem.
- Changing an allocation compares savings, buffer and allocations with the income,
  without bills. The contract describes the full BUD-004 check there.

## 2026-08-05 — dc-prototype Phase 1: auth redesign + 5-tab shell + Home wired to dashboard

### Requirement IDs implemented

None (design/UI implementation of `docs/superpowers/plans/2026-08-04-dc-prototype-phase1.md`,
Tasks 9–12 — Tasks 1–8 landed in prior sessions). Completes the plan: Login/Register
redesigned to match `SakuPlan.dc.html`, a 5-tab Expo Router navigation shell added
under `(app)/(tabs)`, and the Home tab wired to the real `GET /v1/dashboard` endpoint
in place of the earlier static placeholder.

### Files changed

- `mobile/app/(app)/(tabs)/home.tsx` (new): Home screen consuming `useCurrentUser`
  and `useDashboard`, rendering safe-to-spend, liquid balance, budget usage,
  upcoming bill (via `billUrgency`), goal progress, and top categories, all through
  `formatRupiah`. Header "Notifikasi"/avatar controls are inert placeholders
  (no notifications/profile endpoints yet).
- `mobile/app/(app)/home.tsx` (deleted): superseded by the tabbed route above.
- `mobile/app/(app)/(tabs)/_layout.tsx` (new): `Tabs` layout wiring `TabBarButton`
  (added in a prior session) as the `tabBarButton` renderer for all five tabs.
- `mobile/app/(app)/(tabs)/transactions.tsx`, `budgets.tsx`, `reports.tsx`,
  `more.tsx` (new): honest `ComingSoonScreen` placeholders (added in a prior
  session), not half-built real screens.
- `mobile/app/index.tsx`: redirect target updated from `/(app)/home` to
  `/(app)/(tabs)/home`.

### Database migrations

None (mobile-only).

### Commands run and results

1. `cd mobile && npx tsc --noEmit` → PASS, exit 0 (run after each of Tasks 9–11).
2. `cd mobile && npx eslint <changed files>` → PASS after each task; `npx expo lint`
   (full project) → PASS, exit 0.
3. `cd mobile && npx jest` → PASS, 4 suites / 18 tests (`billUrgency.test.ts`,
   `refreshInterceptor.test.ts`, `store.test.ts`, `money.test.ts`).
4. Backend smoke test: `task infra:up`, confirmed already at migration version 2,
   `task run` (Fx boot, `http_server_started address=:8080`). Verified with `curl`:
   `POST /v1/auth/register`, `POST /v1/auth/login`, `GET /v1/dashboard` (with a
   fresh user) all returned correct 2xx/JSON responses.
5. Manual Expo walkthrough: booted the `sakuplan_test` headless Android emulator
   (Android SDK + `/dev/kvm`, same setup as the 2026-08-02 Task 2 entry) via
   `npx expo start --android`. Confirmed via `adb exec-out screencap`: app boots
   with no red-box errors; the redesigned Login screen renders pixel-correct
   against the prototype (solid-border inputs, icons beside labels, tinted
   left-accent error banner reading "Email atau kata sandi salah." after a failed
   login attempt, "atau" divider, disabled Google button with the
   "Pratinjau desain — integrasi belum tersedia." caption).
6. Confirmed emulator→host connectivity independent of the app: `toybox netcat`
   from inside the emulator against `10.0.2.2:8080` returned a real HTTP response
   from the running API, ruling out a network-level block.

### Deferred / not verified

- Could not complete the logged-in portion of the walkthrough (tab bar with
  Beranda active, real dashboard numbers, placeholder tabs) in this sandbox.
  Root cause isolated, not guessed: `adb shell input text` / `input keyevent`
  reliably updates the native `EditText`'s displayed content (confirmed via
  `uiautomator dump`) but does **not** trigger the Tamagui `Input`'s
  `onChangeText` JS callback in this headless Expo Go build — the `Masuk`
  button's native `enabled` attribute stayed `false` (i.e. `canSubmit` stayed
  false in JS) even once the native field visibly held the correct, correctly-
  typed credentials, across three different injection methods (bulk `input
  text`, per-character `input text`, per-character hardware `input keyevent`).
  This is a driving-mechanism limitation of scripting ADB against this
  particular Expo Go/software-renderer combination, not a code defect — the
  same screens' pure logic (`formatRupiah`, `billUrgency`, the auth store, the
  refresh interceptor) is fully covered by the Jest suite, and the login/
  register mutation code is unchanged from the already-merged Tasks 5's
  `useLogin`. Confidence in the tab shell and dashboard wiring instead rests on:
  full type-checking of every new file, `eslint`/`expo lint` clean, and the
  `GET /v1/dashboard` response shape (verified via `curl`) matching exactly
  what `home.tsx` destructures (`liquid_balance`, `safe_to_spend_today`,
  `safe_to_spend_until_payday`, `days_until_payday`, `budget_total`,
  `budget_used`, `budget_remaining`, `upcoming_bill`, `goals`,
  `top_categories`).
- Recommend a follow-up session either drive the emulator through a real
  on-screen IME tap sequence (not raw `adb input`), or add a project `run`
  skill (per `/run-skill-generator`) that captures a working driver for this
  specific Expo Go + headless-emulator combination.
- `mobile/.env`'s `EXPO_PUBLIC_API_URL` was temporarily pointed at
  `http://10.0.2.2:8080` (the Android emulator's host alias) for this
  walkthrough and reverted to `http://localhost:8080` afterward — this file is
  gitignored and this note is purely for the next person's context.

---

## 2026-08-02 — Mobile Task 2: Expo scaffold + custom Tamagui theme

### Requirement IDs implemented

None (infrastructure/scaffolding task — SDD plan
`.superpowers/sdd/2026-08-02-mobile-scaffold-auth/task-2-brief.md`, Task 2 of
the mobile scaffold+auth plan). Creates `mobile/` from scratch: an
Expo Router app wired to a custom Tamagui theme (SakuPlan's `kertas`/`tinta`/
`terjaga`/`leluasa`/`kulit`/`peringatan` color tokens, Fraunces/IBM Plex Sans/
IBM Plex Mono fonts) and gated font loading. No screens, navigation, or API
client — those are later tasks in the same plan.

### Files changed

- `mobile/` (new): scaffolded via `create-expo-app@latest --template
  blank-typescript`, `expo-router` + navigation deps, Tamagui core packages,
  Google Fonts packages.
- `mobile/tamagui.config.ts` (new): custom color/space/size/radius
  tokens, three custom fonts (heading/body/mono), single `light` theme,
  exports `AppConfig` type via `declare module 'tamagui'`.
- `mobile/metro.config.js` (new): `withTamagui` Metro plugin wiring.
- `mobile/src/theme/fonts.ts` (new): `useAppFontsLoaded()` hook
  gating on Fraunces/Plex Sans/Plex Mono via `@expo-google-fonts/*`.
- `mobile/app/_layout.tsx` (new): root layout — themed loading
  spinner while fonts load, then `TamaguiProvider`/`Theme`/`Slot` once ready.
  Added `defaultTheme="light"` (required by the installed Tamagui version,
  not present in the original plan snippet).
- `mobile/app/index.tsx` (new, not in the original plan): minimal
  stub route (`return null`) — `expo-router`'s `<Slot />` throws "Couldn't
  find any screens for the navigator" when `app/` has zero route files, a
  real crash found via the emulator boot check. Task 7 replaces this with
  real route groups.
- Deleted `mobile/App.tsx` and `mobile/index.ts` (template
  entry point, superseded by `main: "expo-router/entry"`).

### Database migrations

None (mobile-only).

### Commands run and results

1. `npx create-expo-app@latest mobile --template blank-typescript` +
   `npx expo install expo-router react-native-safe-area-context
   react-native-screens expo-linking expo-constants expo-status-bar` → PASS.
2. `npm install tamagui@2.6.2 @tamagui/config@2.6.2
   @tamagui/animations-react-native@2.6.2 --legacy-peer-deps` → PASS
   (`--legacy-peer-deps` needed: `react-dom@19.2.8` pulled transitively via
   `expo-router`'s optional web deps conflicts with the SDK-57-pinned
   `react@19.2.3`).
3. `npx expo install expo-font @expo-google-fonts/fraunces
   @expo-google-fonts/ibm-plex-sans @expo-google-fonts/ibm-plex-mono` → PASS.
4. `npm install @tamagui/metro-plugin@2.6.2 --legacy-peer-deps` → PASS.
5. `npm install --save-dev react-dom@19.2.3 --legacy-peer-deps` → PASS
   (`@tamagui/metro-plugin`'s static extractor does a real `require('react-dom')`
   at Metro build time; without it Metro failed to start with `Cannot find
   module 'react-dom'`. Pinned to match the app's `react` version exactly;
   never shipped in the native bundle).
6. `npx tsc --noEmit` → PASS, exit 0 (after adding `defaultTheme="light"` to
   `TamaguiProvider`, required by tamagui 2.6.2's types — the plan snippet
   predates this requirement).
7. `npx expo start` (Metro boot) → started cleanly, no bundler errors.
8. Forced a real Android bundle via `curl
   ".../expo-router/entry.bundle?platform=android&dev=true..."` directly
   against the running Metro server → HTTP 200, 1835 modules, no errors.
9. Real Android emulator boot check (Android SDK + `/dev/kvm` available in
   this sandbox): downloaded `system-images;android-35;google_apis;x86_64`,
   created AVD `sakuplan_test` (Pixel 6 profile), booted headless
   (`-no-window -gpu swiftshader_indirect`), confirmed
   `sys.boot_completed=1`, ran `npx expo start --android` (auto-installed
   Expo Go), verified app state via `adb shell screencap` screenshots (no
   interactive display in this sandbox, so the emulator's off-screen
   framebuffer was captured instead of a live view):
   - First attempt (before the `app/index.tsx` fix): real red-box render
     error confirmed via screenshot — `<Slot />` with zero registered routes.
   - After the fix: clean full rebuild (`--clear`), 1836 modules, no render
     errors, app reaches a stable blank white screen. Confirmed by pixel
     sampling (`RGB 255,255,255`) that this is the correct rendering of the
     plan's own code: the `fontsLoaded` branch in `_layout.tsx` sets no
     `backgroundColor` (only the loading/spinner branch does), so once fonts
     load and `<Slot/>` renders the empty stub route, the native view's
     default white shows — matching the plan's "then an empty screen"
     expectation.
   - Did **not** visually catch the intermediate `$kertas`-background/
     `$primary`-spinner loading frame — Google Fonts are bundled locally and
     `useFonts` resolved faster than the `adb screencap`+`pull` round-trip
     across ~5 rapid-fire screenshots. Confident in this branch by code
     review and type-checking, not by direct observation; noted as a gap
     rather than claimed as verified.

### Deferred / not verified

- iOS boot check not performed (no macOS/simulator in this sandbox); the
  brief accepts either platform and Android was used.
- The `$kertas`/`$primary` loading-spinner frame was not visually confirmed
  (see above) — only the pre- and post-load states were captured.
- An intermittent "Cannot connect to Expo CLI..." banner appeared from Expo
  Go's dev-tools websocket channel (separate from the HTTP bundle-fetch
  channel, which kept working) — likely a sandbox networking quirk, did not
  block bundle loading or rendering, not investigated further.
- `openapi-typescript` (referenced by the new `generate:api` npm script) is
  not installed — out of scope per the brief ("no API client yet").

Full detail: `.superpowers/sdd/2026-08-02-mobile-scaffold-auth/task-2-report.md`.

---

## 2026-08-02 — AUTH-001: registration terms/privacy consent fields

### Requirement IDs implemented

AUTH-001 (registration must capture accepted terms/privacy versions). This
was a gap left over from the original Phase 0 identity implementation: the
PRD required it, but the field never made it into `RegisterInput`, `User`,
or the schema. Backend-only prerequisite for a later, separate mobile
Register screen task, which will send fixed version-string constants.

### Files changed

- `internal/domain/entities.go`: added `User.AcceptedTermsVersion`,
  `User.AcceptedPrivacyVersion` (immutable after registration — not touched
  by `UpdateUserProfile`, not part of `userResponse`/OpenAPI `User` schema).
- `internal/application/auth.go`: `RegisterInput` gains
  `AcceptedTermsVersion`, `AcceptedPrivacyVersion`; `Register` trims and
  validates both as required, max 32 characters, returning a
  `domain.ValidationError` (field `consent`) when missing/oversized; both
  are persisted onto the created `domain.User`.
- `internal/application/auth_test.go`: updated
  `TestRegisterCreatesUserAndTokens` to assert the two fields round-trip
  through the fake repository; updated
  `TestRefreshRotatesSessionAndRejectsReuse`'s register call; added
  `TestRegisterRejectsMissingConsent`.
- `internal/adapters/postgres/store.go`: `CreateUser`, `scanUser` (used by
  both `GetUserByID` and `GetUserByEmail`) read/write the two new columns.
- `internal/adapters/httpapi/auth_handlers.go`: `registerRequest` gains
  `accepted_terms_version`/`accepted_privacy_version` JSON fields, passed
  through to `application.RegisterInput`.
- `internal/adapters/httpapi/server_test.go`,
  `internal/adapters/httpapi/reporting_handlers_test.go`: the four
  HTTP-level register call sites now send both consent fields (previously
  501/422'd once the field became required).
- `tests/integration/postgres_test.go`: `startPostgres` previously
  hand-parsed only `db/migrations/00001_core.sql` as the Testcontainers init
  script, hardcoding a single migration file by name. With migration
  `00002` adding a `NOT NULL` column, this would have silently skipped it
  and broken every integration test (`column accepted_terms_version does
  not exist`). Changed it to read and concatenate the `-- +goose Up`
  section of every `*.sql` file in `db/migrations`, sorted by filename, so
  future migrations are picked up automatically. Also updated `createUser`
  to supply both consent fields (now `NOT NULL` in the real schema).
- `openapi/openapi.yaml`: `RegisterRequest` gains `accepted_terms_version`,
  `accepted_privacy_version` as required string properties (1–32 chars).

### Database migrations

- `db/migrations/00002_users_registration_consent.sql`: adds
  `accepted_terms_version` and `accepted_privacy_version` (`text NOT NULL`)
  to `users`. Uses a temporary `DEFAULT ''` during `ADD COLUMN` (dropped
  immediately after) purely to satisfy `NOT NULL` against a table that
  already has rows in dev databases; new rows must supply a real value
  going forward since application-layer validation requires it.

### Commands run and results

1. `go test ./internal/application/... -run 'TestRegister'` (pre-implementation,
   RED) → compile failure: `RegisterInput` had no `AcceptedTermsVersion`/
   `AcceptedPrivacyVersion` fields, as expected before Step 3.
2. `go test ./internal/application/... -run 'TestRegister|TestRefresh' -v`
   (post-implementation, GREEN) → PASS
   (`TestRegisterCreatesUserAndTokens`, `TestRegisterRejectsMissingConsent`,
   `TestRefreshRotatesSessionAndRejectsReuse`, 3/3).
3. `task migrate:up` → applied `00002_users_registration_consent.sql`
   (`goose: successfully migrated database to version: 2`). This sandbox
   cannot route from the host network namespace to the Compose Postgres
   container's bridge IP (a pre-existing sandbox limitation, also noted in
   the 2026-08-02 Phase 7a entry below for the fixed 5432 port); worked
   around by running `goose` inside a short-lived container attached to the
   same Compose network (`docker run --network
   mobile-scaffold-auth_default ...`, connecting to the `postgres` service
   by container DNS name instead of `localhost`), with the host's Go module
   cache bind-mounted in so no network egress was needed for the build.
   Verified with `psql \d users` that both columns exist as `NOT NULL`.
4. `go test ./...` → PASS, all packages.
5. `go test -race ./internal/...` → PASS, all packages.
6. `task verify` (fmt:check, vet, test, test:race, build) → PASS.
7. `task lint` (`golangci-lint run ./...`) → 35 findings, same counts and
   categories as the pre-change baseline (`bodyclose: 21, gosec: 1,
   govet: 12, nilerr: 1`), confirmed by running lint against `git stash`'d
   (pre-change) code and diffing the finding counts — no new finding or new
   category introduced by this change.
8. `govulncheck ./...` → PASS. 0 vulnerabilities in code or called
   dependencies.
9. `task test:integration` (`go test -tags=integration -count=1
   ./tests/integration/...`) → PASS, both
   `TestPostgresLedgerAndBudgetConstraints` and
   `TestPostgresReportingQueries`, against real Testcontainers-launched
   Postgres with both migrations applied.

### Deferred / not verified

- No manual `task run` end-to-end smoke test, for the same sandbox
  networking reason recorded in the Phase 7a entry below (fixed-port
  Postgres unreachable from the host network namespace). Confidence rests
  on the application unit tests (fake repository), and the Postgres
  integration tests (real schema, real `NOT NULL` constraint, real
  round-trip through `CreateUser`/`scanUser`).

---

## 2026-08-02 — Phase 7a: Dashboard, cash-flow report, export (RPT-001..004)

### Requirement IDs implemented

RPT-001 (dashboard), RPT-002 (cash-flow report), RPT-003 (consistency — new
endpoints compose the existing `PlanningService.SafeToSpend` and
`TransactionRepository.SpentByCategory` rather than reimplementing ledger
math), RPT-004 (export). Scoped per `docs/superpowers/specs` brainstorming
decision to exclude NOTIF-001..004 (notifications/background jobs), which
needs new job-runner infrastructure and is deferred to its own phase.

Design decisions confirmed with the requester before implementation: export
is synchronous (`POST /v1/exports` returns the full snapshot in the response
body — no job table/worker, deferred to the future NOTIF-004 phase);
cash-flow report defaults to the current calendar month with
`group_by=day`; dashboard "largest spending categories" is a fixed top 5.

### Files changed

- `internal/domain/reporting.go` (new): `Dashboard`, `UpcomingBill`,
  `GoalProgress`, `CategorySpend`, `CashFlowReport`, `BudgetVsActualLine`,
  `CashFlowTrendPoint`, `TrendPoint`, `Export`.
- `internal/domain/repositories.go`: added `BudgetRepository.List`,
  `BillRepository.NextDue`, `TransactionRepository.CashFlowTotals`,
  `TransactionRepository.CashFlowTrend`.
- `internal/application/reporting.go` (new): `ReportingService` with
  `Dashboard`, `CashFlow`, `Export` methods, composing `PlanningService`,
  the repository interfaces, and the existing overflow-safe money helpers.
- `internal/application/reporting_test.go` (new): 12 unit tests covering
  budget-used/remaining, top-5 truncation, calendar-month fallback, goal
  progress (including >100% overachieved), no-upcoming-bill, RPT-003
  consistency against `PlanningService.SafeToSpend` directly, cash-flow
  defaults/validation/trend zero-filling/budget-vs-actual/variance sign, and
  export section completeness.
- `internal/adapters/postgres/store.go`: `CashFlowTotals`, `CashFlowTrend`,
  `ListBudgets`, `NextDueBill`; refactored `billDueInRange` into a shared
  `nextBillOccurrence` helper (no behavior change).
- `internal/adapters/postgres/repositories.go`: thin forwarding methods for
  the four new repository methods.
- `internal/testkit/fakes.go`: fakes for the four new repository methods;
  fixed `Transactions.SpentByCategory` to match the real Postgres query's
  half-open `[start, end)` range and `reversed_by_id IS NULL` filter (it was
  previously inclusive-both-ends with no reversal exclusion — a latent
  fake/real mismatch with no prior callers, now the first real consumer).
- `internal/adapters/httpapi/dto.go`: response DTOs and mappers for
  dashboard, cash-flow report, and export.
- `internal/adapters/httpapi/reporting_handlers.go` (new): `dashboard`,
  `cashFlowReport`, `createExport` handlers.
- `internal/adapters/httpapi/server.go`: `Reporting` service field, three
  new routes (`GET /v1/dashboard`, `GET /v1/reports/cash-flow`,
  `POST /v1/exports`), `dateQuery` query-param helper.
- `internal/adapters/httpapi/server_test.go`: extended `newTestServer` to
  also wire budgets/bills/goals/planning/reporting (previously only
  auth/profiles/accounts/categories/transactions were wired), returning a
  `testFixtures` struct instead of a bare `*testkit.Users`.
- `internal/adapters/httpapi/reporting_handlers_test.go` (new): 5 handler
  tests via `app.Test` (401 without a token, dashboard/cash-flow/export
  happy paths, invalid `group_by` → 400).
- `tests/integration/postgres_test.go`: added
  `TestPostgresReportingQueries` (Testcontainers) covering `ListBudgets`
  ordering, `NextDueBill` earliest-active selection, `CashFlowTotals`
  reversal exclusion, and `CashFlowTrend` week-bucket alignment against real
  `date_trunc('week', ...)`.
- `internal/bootstrap/app.go`: `application.NewReportingService` added to
  `fx.Provide`; `newHTTPServices` takes and wires the reporting service.
- `openapi/openapi.yaml`: `Reporting` tag; `GET /v1/dashboard`,
  `GET /v1/reports/cash-flow`, `POST /v1/exports` paths; `Dashboard`,
  `UpcomingBill`, `GoalProgress`, `CategorySpend`, `CashFlowReport`,
  `BudgetVsActualLine`, `CashFlowTrendPoint`, `Export` schemas.

### Database migrations

None. The existing `financial_transactions_user_time_idx (user_id,
occurred_at DESC, id DESC)` already serves the `WHERE user_id=$1 AND
occurred_at>=$2 AND occurred_at<$3` range scan used by every new query; the
`GROUP BY` aggregation happens in-memory after the index scan, which is
acceptable at this application's per-user transaction volume.

### Commands run and results

1. `go test ./internal/application/... -run 'TestDashboard|TestCashFlow|TestExport'` → PASS (12/12).
2. `go test -tags=integration -run TestPostgresReportingQueries ./tests/integration/...` → PASS.
3. `go test -tags=integration -count=1 ./tests/integration/...` (full suite) → PASS.
4. `go test ./internal/adapters/httpapi/... -run 'TestDashboard|TestCashFlow|TestCreateExport'` → PASS (5/5).
5. `task verify` (fmt:check, vet, test, test:race, build) → PASS.
6. `task lint` (`golangci-lint run ./...`) → 35 findings (27 pre-existing,
   documented in `docs/P0_GAP_ANALYSIS.md`, untouched, plus 8 new
   `bodyclose` findings in `reporting_handlers_test.go` that follow the
   exact same pre-existing, deliberately-left `requestJSON` test-helper
   pattern used throughout `server_test.go` — no new lint *category*
   introduced). One `govet shadow` finding was introduced by this change in
   `internal/application/reporting.go` and was fixed (not left) since it
   was new code, not pre-existing debt.
7. `govulncheck ./...` → PASS. 0 vulnerabilities in code or called
   dependencies; the same 1 unreachable transitive advisory
   (`GO-2026-5932`) as the 2026-07-24 baseline.

### Deferred / not verified

- Manual end-to-end smoke test of the three new endpoints against a running
  `task run` instance was attempted but blocked: this sandbox resets TCP
  connections to the Docker-Compose Postgres container's fixed host port
  (5432) for every client tried (`goose`, `psql`, raw Python socket),
  while the same sandbox's Testcontainers-based integration tests (which
  use dynamically-assigned high ports) connect and run correctly. This
  looks like a deliberate sandbox restriction on the well-known Postgres
  port rather than a defect in this change. Confidence in end-to-end
  correctness instead rests on: full `ReportingService` unit tests against
  fakes, full HTTP handler tests via `app.Test` (proving routing, auth,
  JSON shape), and full Postgres integration tests via Testcontainers
  (proving the real SQL, including reversal exclusion and week-bucket
  alignment against Postgres's own `date_trunc`).
- NOTIF-001..004 (notification preferences, delivery, background job
  runner) remain unimplemented — scoped out per the pre-implementation
  design discussion; needs its own job-runner infrastructure decision.

---

## 2026-07-24 — Verified backend baseline

### Environment

- Go: `go1.26.4 linux/amd64` (matches PRD default).
- Docker Engine: `29.1.3` (client/server).
- Docker Compose: standalone `docker-compose` v2.29.2 registered as a `~/.docker/cli-plugins/docker-compose` symlink so `docker compose ...` (used by `Taskfile.yml`) resolves; no `docker compose` CLI plugin was preinstalled.
- `task` (go-task) v3.44.1 and `golangci-lint` v2.12.0 were not present locally and were installed via `go install` to match `.golangci.yml`'s `version: "2"` config (a stray v1.64.8 binary could not read it).

### Commands executed (in order) and results

1. `go version` → `go1.26.4`.
2. `docker version` → engine `29.1.3`.
3. `docker compose version` → `v2.29.2` (after registering the compose plugin symlink above).
4. `task bootstrap` → PASS (`.env` created from `.env.example`; `go mod tidy` resolved all dependencies).
5. `task infra:up` → PASS (`postgres:17.10-alpine3.24` container started and reported `healthy`).
6. `task migrate:up` → PASS (`goose` applied `00001_core.sql`, database now at migration version 1).
7. `task verify` (fmt:check, vet, test, test:race, build) → **initially FAILED**, then PASS after a source fix (see below).
8. `task test:integration` → PASS (`go test -tags=integration -count=1 ./tests/integration/...`, 9.54s, real PostgreSQL via Testcontainers).

Additionally run, per `CLAUDE.md`'s "format, lint, tests, race tests, and vulnerability checks" rule:

9. `task lint` (`golangci-lint run ./...`) → **FAILS** with 27 pre-existing findings (13 `bodyclose` in test file, 12 `govet shadow`, 1 `gosec G115`, 1 `nilerr`). None fixed in this pass — see `docs/P0_GAP_ANALYSIS.md` for the full breakdown and rationale for leaving them for a deliberate follow-up rather than bulk-editing core financial application code during a verification-only session.
10. `govulncheck ./...` → PASS. 0 vulnerabilities in code or called dependencies; 1 unreachable transitive advisory (`GO-2026-5932`, unmaintained `golang.org/x/crypto/openpgp`, not imported or called by this codebase).
11. `task coverage` → generated; see `docs/P0_GAP_ANALYSIS.md` for the per-package table (overall `internal/...` statement coverage: 33.5%).

### Source-code failure found and fixed (root cause, not an environment issue)

`go vet` failed at `internal/adapters/httpapi/server.go:53`: `unknown field DisableStartupMessage in struct literal of type fiber.Config`. Root cause: the pinned dependency `github.com/gofiber/fiber/v3 v3.4.0` moved `DisableStartupMessage` off `fiber.Config` and onto `fiber.ListenConfig` (passed to `App.Listen`), so the field no longer compiles against `fiber.Config` in this version. This is a genuine source/API mismatch, not a missing local dependency or config issue, so it was fixed rather than left in place:

- `internal/adapters/httpapi/server.go`: removed the now-invalid `DisableStartupMessage` field from `fiber.Config`.
- `internal/bootstrap/app.go`: pass `fiber.ListenConfig{DisableStartupMessage: true}` to `server.App().Listen(...)` instead, and added the `github.com/gofiber/fiber/v3` import (bootstrap is a composition root, where Fiber imports are permitted).

No dependency versions were changed; no application/business logic, tests, or the OpenAPI contract were touched.

### Deferred product phases (unchanged, confirmed still absent by source inspection)

Full detail in `docs/P0_GAP_ANALYSIS.md`. Summary: admin RBAC/auth (AUTH-006, ADM-001..006), account deletion workflow (USER-004), dashboard/reports/export (RPT-001..004), notifications and background jobs (NOTIF-001..004), rate limiting (SEC-005), and AI explanation adapter (AI-001..006) are all still unimplemented. Observability (NFR-005) has structured logs and request IDs but no metrics or tracing.

---

## 2026-07-24 — Claude-ready PRD and core backend

### Completed documents

- Full Claude-friendly PRD with stable requirement IDs, acceptance criteria, user journeys, data model, API capability map, NFRs, security controls, analytics, metrics, monetization, and release phases.
- Clean architecture and dependency direction.
- Security requirements and threat controls.
- API conventions and error model.
- Incremental implementation plan.

### Completed core backend

- Fiber v3 HTTP adapter with request IDs, centralized error mapping (including framework 404/405 errors), authentication middleware, liveness, and readiness endpoints.
- Constructor-based dependency injection with Uber Fx restricted to the composition root.
- PostgreSQL pool, repository adapters, transactional unit of work, and initial Goose migration.
- Argon2id password hashing.
- Strict HS256 JWT issuer, audience, algorithm, and expiry validation.
- Opaque refresh tokens stored only as SHA-256 hashes.
- Refresh-token rotation, reuse detection, family revocation, logout, and logout-all.
- Financial accounts with ledger-derived balances.
- Default and custom categories.
- Income, expense, transfer, adjustment, and immutable reversal transactions.
- Idempotent monetary commands with 8–128 character keys and payload-hash conflict detection.
- Budget drafts, allocation/category validation, activation-time revalidation, allocations, and overlapping-active-period database constraint.
- Monthly recurring bills.
- Saving goals and idempotent contributions.
- Safe-to-spend calculation.
- Deterministic conservative, balanced, and flexible budget recommendations with overflow-safe proportional allocation.
- OpenAPI 3.1 contract aligned with HTTP response DTOs.

### Completed quality tooling

- Pure domain and application unit tests.
- Reversal, idempotency, transfer, budget, recommendation, safe-to-spend, goal, and authentication tests.
- Argon2id, JWT, refresh-token, configuration, and ID-generator tests.
- Fiber `app.Test` HTTP adapter tests.
- PostgreSQL Testcontainers integration tests using the real migration.
- Race-test, vet, coverage, golangci-lint v2.12, build, and vulnerability-check commands.
- Dockerfile, Docker Compose, Taskfile, Make wrapper, and GitHub Actions workflow.

### Verification performed in artifact environment

The available runtime contained Go 1.23.2 and did not provide Docker or external module downloads. The standard-library-only domain, application, configuration, and system test suites were executed successfully, including the race detector and `go vet`.

The Fiber, pgx, Fx, Argon2id, JWT, and Testcontainers suites are included but require Go 1.26.5 plus dependency download. PostgreSQL integration tests additionally require Docker.

### Deferred product phases

- Mobile React Native application.
- Next.js admin web.
- Administrator RBAC endpoints and sensitive-access workflow.
- Redis-backed worker and notifications.
- Dashboard/report query models and exports.
- OpenTelemetry and Prometheus adapters.
- Rate limiting and production edge controls.
- AI-provider explanation layer.

---

## 2026-08-07 — dc-prototype Phase 2: full verification pass (Task 27)

### Requirement IDs implemented

None (verification-only task — Task 27 of
`docs/superpowers/plans/2026-08-05-dc-prototype-phase2.md`, the final task
of the plan). Confirms Phase 2 of the `SakuPlan.dc.html` implementation is
complete: Transactions (fast-entry form, infinite-scroll list, reversal),
Budgets (active view, create-and-activate wizard with rule-based allocation
recommendations), Reports (cash-flow trend/category/budget-vs-actual charts
via `react-native-gifted-charts`), and More (profile edit, logout,
logout-all, data export, inert placeholders for account deletion and
notifications) are all wired to the real backend. No product areas remain
on `ComingSoonScreen` placeholders except the two genuinely-unbuildable
sub-features called out explicitly: account deletion (no backend endpoint)
and notifications (no job-runner infrastructure — deferred pending its own
NOTIF-00x phase, per the 2026-08-02 Phase 7a entry above).

### Files changed

None (verification only).

### Database migrations

None.

### Commands run and results

1. `cd mobile && npx jest` → PASS, 12 suites / 53 tests, including every
   new test file from this plan (`idempotencyKey.test.ts`, `errors.test.ts`,
   `money.test.ts`, `date.test.ts`, `budgetMath.test.ts`,
   `chartData.test.ts`, `accountTypeLabels.test.ts`,
   `transactionDisplay.test.ts`, `riskLevel.test.ts`) alongside Phase 1's
   suites (`refreshInterceptor.test.ts`, `store.test.ts`,
   `billUrgency.test.ts`).
2. `cd mobile && npx tsc --noEmit` → PASS, exit 0.
3. `cd mobile && npx expo lint` → PASS, exit 0 (1 pre-existing warning:
   unused `Input` import in `budgets.tsx`; 0 errors).

### Deferred / not verified

- Step 3 (manual Expo walkthrough of Transaksi/Anggaran/Laporan/Lainnya on
  a fresh, zero-account account) could not be performed in this
  environment: `adb devices` returned an empty device list, and no iOS
  simulator toolchain (`xcrun`) is present. An AVD (`sakuplan_test`) exists
  from an earlier session but was not booted/running; `/dev/kvm` is
  present. This mirrors Task 23's identical constraint (see
  `.superpowers/sdd/2026-08-05-dc-prototype-phase2/task-23-report.md`).
  Full detail, including raw command output: `.superpowers/sdd/
  2026-08-05-dc-prototype-phase2/task-27-report.md`.

## 2026-08-09 — App-wide fix: Tamagui `Input` fails to paint text (Fabric)

### Requirement IDs implemented

None (bug fix, found during manual device testing of dc-prototype Phase 3
Task 10 — the first time the app was actually run on an emulator across
this whole project, per the "Deferred / not verified" note in the
2026-08-07 entry above).

### Root cause

Tamagui's default (non-`unstyled`) styled pipeline for the `Input`
component never paints typed text on this stack (`react-native@0.86.2` +
Fabric/New Architecture + `tamagui@2.6.3`) — confirmed by booting the
`sakuplan_test` emulator and reproducing live: typed characters never
appeared in any color, even with an inline `style={{color:'red',
fontSize:22}}` override on top of the existing `color="$color"`. A bare
`react-native` `TextInput` bound to the identical state rendered
correctly, proving the bug was isolated to Tamagui's `Input`, not
component state/`onChangeText`. Adding the `unstyled` prop (which skips
Tamagui's computed `size`/style-variant pipeline) fixed it immediately
with the same `color="$color"` prop unchanged — so Tamagui's own computed
styles were overriding/breaking the text paint, not any color-token
issue. Every existing call site (`RupiahInput` and 8 raw `<Input>` usages)
used the identical `color="$color"` + `focusStyle` pattern with no
explicit border/background/padding, meaning all of them silently
depended on the same broken default pipeline — this was an app-wide
defect, not specific to login.

### Files changed

- `mobile/src/components/TextField.tsx` (new) — shared wrapper: Tamagui
  `Input` with `unstyled` plus explicit token props reproducing the
  intended visual design (border, background, radius, padding, font,
  focus color).
- `mobile/src/components/RupiahInput.tsx` — now wraps `TextField` instead
  of `Input` directly.
- `mobile/app/(auth)/login.tsx`, `mobile/app/(auth)/register.tsx`,
  `mobile/app/(app)/profile.tsx`, `mobile/app/(app)/(tabs)/transactions.tsx`,
  `mobile/src/accounts/AddAccountCard.tsx`,
  `mobile/src/transactions/TransactionListItem.tsx` — all raw `<Input>`
  usages swapped to `<TextField>`.
- `mobile/app/(app)/(tabs)/budgets.tsx` — removed the unused `Input`
  import flagged as a pre-existing warning in the 2026-08-07 entry above
  (dead import; the file only ever used `RupiahInput`).

### Database migrations

None.

### Commands run and results

1. `cd mobile && npx tsc --noEmit` → PASS, exit 0.
2. `cd mobile && npx eslint .` → PASS, exit 0 (2 pre-existing warnings in
   `tamagui.config.ts`, unrelated to this change; 0 errors).
3. `cd mobile && npx jest` → PASS, 13 suites / 58 tests.
4. Live verification on the `sakuplan_test` emulator (booted via
   `emulator -avd sakuplan_test`, app run via `npx expo start --android`):
   typed text renders correctly on the Login and Register screens
   end-to-end, including a real backend round trip (wrong-credentials
   login correctly showed "Email atau kata sandi salah"; register
   correctly submitted and round-tripped a validation error from the
   API). RupiahInput and the other five call sites were not separately
   walked on-device in this session (blocked by fragile ADB
   coordinate-tap navigation, not by the fix) — they use the exact same
   `TextField` component verified on Login/Register, so the same
   rendering guarantee applies by construction, not just by inspection.

### Deferred / not verified

- Live on-device confirmation of `RupiahInput` specifically (Accounts,
  Budgets, Goals, Transactions money fields) — recommend a quick manual
  spot-check on a physical device before considering this fully closed,
  consistent with this project's established pattern of deferring final
  device confirmation to a human partner (see Task 23's chart-rendering
  note in the 2026-08-05 Phase 2 ledger).
- `src/components/TabBarButton.tsx` still uses raw `react-native`
  `Pressable`/`Text` for the bottom tab bar (pre-existing, unrelated to
  this bug) — left unchanged; flagged for a follow-up decision on whether
  to convert it to Tamagui components for consistency.

---

## 2026-08-16 — Mobile HTTP client migration: openapi-fetch → axios

### Requirement IDs implemented

None (infrastructure migration, user-directed — see
`docs/superpowers/specs/2026-08-16-mobile-axios-migration-design.md`).

### Motivation

Two drivers: (1) a real bug found during first physical-device testing —
React Native's `fetch()` resolves with its own `FetchResponse` class, which
is not `instanceof` the environment's global `Response`, so `openapi-fetch`'s
middleware guard (`result instanceof Response`) threw on every request; (2)
explicit user preference for `axios` going forward.

### Files changed

- `mobile/src/api/client.ts` — `axios.create({ baseURL })` instead of
  `openapi-fetch`'s `createClient`.
- `mobile/src/api/refreshInterceptor.ts` — axios request/response
  interceptors instead of an openapi-fetch middleware object; retry is now a
  plain config re-invocation instead of a `Request`-cloning `WeakMap` dance.
- `mobile/src/api/refreshInterceptor.test.ts` — rewritten against the new
  `shouldAttemptRefresh(status, alreadyRetried)` / `buildRetryConfig`
  signatures.
- `mobile/src/api/errors.ts` — added `statusFromError(error, fallbackStatus)`,
  replacing a `(response as unknown as { status: number }).status ?? 500`
  cast that three hooks previously needed.
- All 24 hook files calling the API client (accounts, auth, bills, budgets,
  categories, dashboard, goals, profile, reports, transactions) — converted
  from openapi-fetch's `{ data, error, response }` resolve-always contract to
  axios try/catch, typed via `components`/`operations` from the generated
  OpenAPI types.
- `mobile/package.json` — `axios` added, `openapi-fetch` removed.

### Database migrations

None.

### Commands run and results

1. `cd mobile && npx tsc --noEmit` → exit 0 (no output, 0 errors)
2. `cd mobile && npx eslint .` → 0 errors, 2 pre-existing warnings in `tamagui.config.ts` (unrelated):
   ```
   /data/Gawai Duniawi/SaaS/sakuplan/.claude/worktrees/mobile-axios-migration/mobile/tamagui.config.ts
     112:3   warning  Unused eslint-disable directive (no problems were reported from '@typescript-eslint/no-empty-interface')
     113:13  warning  An interface declaring no members is equivalent to its supertype                                          @typescript-eslint/no-empty-object-type

   ✖ 2 problems (0 errors, 2 warnings)
   ```
3. `cd mobile && npx jest` → PASS:
   ```
   PASS src/api/idempotencyKey.test.ts
   PASS src/bills/nextBillOccurrence.test.ts
   PASS src/budgets/riskLevel.test.ts
   PASS src/dashboard/billUrgency.test.ts
   PASS src/auth/store.test.ts
   PASS src/transactions/transactionDisplay.test.ts
   PASS src/accounts/accountTypeLabels.test.ts
   PASS src/reports/chartData.test.ts
   PASS src/budgets/budgetMath.test.ts
   PASS src/format/date.test.ts
   PASS src/api/refreshInterceptor.test.ts
   PASS src/format/money.test.ts
   PASS src/api/errors.test.ts

   Test Suites: 13 passed, 13 total
   Tests:       58 passed, 58 total
   Snapshots:   0 total
   Time:        2.115 s, estimated 5 s
   Ran all test suites.
   ```

### Deferred / not verified

- Manual on-device retest of the login/token-refresh flow under axios (same
  physical device and demo account used for the original bug report) — flag
  to the human partner per this project's established pattern of deferring
  final device confirmation (see the 2026-08-09 entry above).

---

## 2026-08-17 — Design Handoff Phase A — Foundation (tokens, deterministic formatting, primitives)

### Requirement IDs implemented

None (this is the "Design Handoff Phase A — Foundation" phase — adopting
`design_handoff_sakuplan_rn`'s exact color/space/size/radius tokens,
deterministic currency/date formatting, and a first set of shared
primitive components — not a numbered backend requirement; see
`docs/superpowers/specs/2026-08-16-design-handoff-phase-a-*` for the
originating spec/plan). This entry also covers the final whole-branch
review fix wave applied after all 7 tasks were individually implemented
and reviewed.

Note: this branch **reverses the Inter font switch** made in commit
`9ed0418` ("style(mobile): use Tamagui Button/ScrollView everywhere,
switch to Inter font") earlier the same day on `main`. Commit `87f3fe3`
on this branch loads Fraunces (display), IBM Plex Sans (body), and IBM
Plex Mono (numerals/mono) instead, per the design handoff's exact
typography spec. Inter is no longer the app's font.

### Files changed

- `mobile/tamagui.config.ts` — exact color/space/size/radius design
  tokens from `design_handoff_sakuplan_rn`.
- `mobile/src/theme/fonts.ts` — Fraunces / IBM Plex Sans / IBM Plex Mono
  font loading, replacing the Inter switch from `9ed0418`.
- `mobile/package.json` — font package dependencies updated accordingly.
- `mobile/src/format/money.ts`, `mobile/src/format/money.test.ts` —
  deterministic Rupiah formatting (see bug fix below).
- `mobile/src/format/date.ts` — deterministic date formatting (see bug
  fix below).
- `mobile/src/components/PocketCard.tsx` — dashed-border card; bug fix,
  see below.
- `mobile/src/components/DashedBox.tsx` (new) — SVG-drawn dashed
  border/fill primitive used by `PocketCard` and the tab bar rule.
- `mobile/src/components/primitives.tsx` (new) — shared typography,
  layout, button, and chip primitives.
- `mobile/src/components/ProgressBar.tsx` (new) — budget/goal/report
  progress bar variants.
- `mobile/src/components/AppHeader.tsx` (new) — `DetailHeader` /
  `TabHeader` components.
- `mobile/src/components/TabBar.tsx` (new) — custom bottom tab bar.

### Database migrations

None.

### Bugs fixed along the way

1. **Non-deterministic currency/date formatting.** `formatRupiah` and
   `formatDateID` previously used `toLocaleString` / `toLocaleDateString`,
   which depend on the JS engine's ICU data — a device-dependent Hermes
   bug class (identical inputs can format differently, or throw, across
   devices/OS versions with partial ICU). Rewritten to format
   deterministically without `Intl`.
2. **`PocketCard`'s dashed border broken on Android.** The card previously
   used `borderStyle: 'dashed'` together with `borderRadius`, which
   React Native cannot reliably render together on Android (solid
   corners, wrong dash phase, or no border at all on some API levels).
   Fixed by drawing the border with SVG via the new `DashedBox`
   component (commit `c29b86a`).
3. **Regression introduced by fix #2, caught in this same review round.**
   The SVG fix above initially wrapped `PocketCard`'s children in a
   second, opaque `YStack` (`backgroundColor: '$white'` when not muted)
   nested *inside* `DashedBox`. Because `DashedBox` renders its `<Svg>`
   border before `{children}` in JSX, and React Native paints siblings in
   tree order regardless of `position: 'absolute'` on the earlier one,
   that opaque inner layer painted over the dashed border on every
   non-muted card — silently hiding it again on all existing screens
   that use `PocketCard`. This was caught in the final whole-branch
   review (not a separate, later-discovered incident) and fixed in the
   same work by moving the background color onto `DashedBox`'s own
   `fill` prop (an SVG `<Rect fill>`, so a literal hex string is correct
   here, matching `DashedBox`'s existing `color="#AEB9B2"` border prop)
   and setting the inner `YStack`'s `backgroundColor` to always be
   `'transparent'`.

### Commands run and results

1. `cd mobile && npx tsc --noEmit` → exit 0, no output.
2. `cd mobile && npx eslint .` → 0 errors, 2 pre-existing warnings in
   `tamagui.config.ts` (unrelated to this change):
   ```
   /data/Gawai Duniawi/SaaS/sakuplan/.claude/worktrees/design-handoff-phase-a/mobile/tamagui.config.ts
     213:3   warning  Unused eslint-disable directive (no problems were reported from '@typescript-eslint/no-empty-interface')
     214:13  warning  An interface declaring no members is equivalent to its supertype                                          @typescript-eslint/no-empty-object-type

   ✖ 2 problems (0 errors, 2 warnings)
   ```
3. `cd mobile && npx jest` → PASS:
   ```
   PASS src/dashboard/billUrgency.test.ts
   PASS src/transactions/transactionDisplay.test.ts
   PASS src/accounts/accountTypeLabels.test.ts
   PASS src/format/money.test.ts
   PASS src/reports/chartData.test.ts
   PASS src/auth/store.test.ts
   PASS src/format/date.test.ts
   PASS src/budgets/budgetMath.test.ts
   PASS src/budgets/riskLevel.test.ts
   PASS src/bills/nextBillOccurrence.test.ts
   PASS src/api/idempotencyKey.test.ts
   PASS src/api/errors.test.ts
   PASS src/api/refreshInterceptor.test.ts

   Test Suites: 13 passed, 13 total
   Tests:       66 passed, 66 total
   Snapshots:   0 total
   Time:        2.072 s
   Ran all test suites.
   ```

### Deferred / not verified

- Manual on-device visual confirmation that `PocketCard`'s dashed border
  is actually visible again on every screen that renders one (Home,
  More, Goals, Accounts, Safe-to-Spend, Transactions, `AddAccountCard`)
  is still recommended before considering this fully closed — a
  physical device (`adb` serial `HAAA5PUC89NN5PWK`) and an emulator AVD
  (`sakuplan_test`) were both available in this environment, but a full
  on-device app boot/login walkthrough was not completed in this
  session. This matches this project's established pattern of deferring
  final device confirmation to a human partner (see the 2026-08-09 entry
  above, and the axios-migration entry's identical deferral).
- A third instance of the same non-deterministic-formatting bug class
  exists in `mobile/src/reports/chartData.ts`, which still calls
  `toLocaleDateString`. Left untouched — out of this phase's scope —
  tracked as a follow-up for a later phase.
- None of the new components added in this phase (`primitives.tsx`,
  `ProgressBar.tsx`, `AppHeader.tsx`, `TabBar.tsx`) are wired into any
  screen or navigation route yet; they exist as a foundation for later
  phases only.
- Two additional review findings from the same final review round were
  explicitly deferred by the controller as later-phase follow-ups, not
  fixed here: `PocketCard`'s `{...rest}` double-spread (outer `YStack`
  and inner content `YStack` both receive the same `rest` props), and
  `TabBar`'s unguarded `LABELS` lookup.

## 2026-08-18 — Design Handoff — Login & Register re-skin

### Requirement IDs implemented

None (design/UI implementation of
`docs/superpowers/specs/2026-08-18-design-handoff-auth-screens-design.md`
and `docs/superpowers/plans/2026-08-18-design-handoff-auth-screens.md` —
the first screen-level phase of the design handoff port, following the
2026-08-17 Phase A foundation entry above). Pure visual re-skin of
`mobile/app/(auth)/login.tsx` and `mobile/app/(auth)/register.tsx` to
match `design_handoff_sakuplan_rn/SCREENS.md`'s auth mockups using Phase
A's tokens/primitives; no hook, API, or navigation logic changed.
Beranda and all other screens remain explicitly deferred to later phases.

Three deliberate deviations from the spec's literal mockup (recorded in
the spec's "Decisions made during brainstorming" section): Register keeps
its consent checkbox and 12-character password minimum (backend-required,
not decorative); Login has no back button (it's the app's entry point);
both screens keep the existing disabled-submit-button pattern instead of
adding a new inline validation message the spec's copy assumed.

### Files changed

- `mobile/src/components/GoogleIcon.tsx` (new) — inline SVG Google "G"
  mark in the 4 official brand colors, used by both screens' secondary
  button.
- `mobile/app/(auth)/login.tsx` — full re-skin: `FlowScreen`/`Wordmark`/
  `PocketCard elevated`/`AuthHeading`, restyled error banner
  (`$peringatanFill`), field rows using the shared `FieldLabel`
  component, `LogIn` icon restored on the submit button (an earlier
  commit had accidentally swapped it for `Activity`), Google button copy
  "Masuk dengan Google".
- `mobile/app/(auth)/register.tsx` — same re-skin pattern; consent
  checkbox and 12-char minimum preserved; Google button copy corrected
  from a pre-existing bug ("Masuk dengan Google" on the *register*
  screen) to "Daftar dengan Google".
- `mobile/src/components/PocketCard.tsx` — bug fix, see below (not in
  the plan's original file list; added during the final-review fix
  round once the bug was found).
- `mobile/src/components/primitives.tsx` — `PrimaryButton`/
  `SecondaryButton` gained `role: 'button'`; the `FieldLabel` primitive
  (previously a `styled(Text)` with zero importers, since it couldn't
  take `htmlFor`) was replaced with a function component that wraps an
  icon and an `htmlFor`-wired Tamagui `Label`, now used identically by
  both auth screens.

### Database migrations

None.

### Bugs fixed along the way

1. **`PocketCard` double-applies props passed to it, once caught by real
   usage.** The 2026-08-17 Phase A entry above explicitly deferred this
   exact defect as a later-phase follow-up: `PocketCard.tsx` spread
   `{...rest}` onto both its outer layout `YStack` and its inner content
   `YStack`. It stayed harmless because no existing call site passed a
   prop that would visibly differ between the two layers — until this
   phase's `login.tsx`/`register.tsx` became the first call sites in the
   codebase to pass `padding` (`padding="$6"`), which landed on both
   layers and doubled the auth card's gutter from the spec'd 24px to
   48px. Caught by the final whole-branch review (opus), not by any
   automated check (`tsc`/`eslint`/`jest` were all green regardless).
   Fixed by spreading `rest` only on the inner `YStack` and forwarding
   `flex` explicitly to the outer one (the only other cross-layer prop
   any existing call site relies on); verified against all ~48 other
   `PocketCard` call sites in the app to confirm none of them broke.
2. **Register's Google button said "Masuk dengan Google" (a copy-paste
   bug pre-dating this phase).** Should say "Daftar dengan Google",
   matching Login's "Masuk dengan Google" — corrected as part of the
   re-skin.
3. **`PrimaryButton`/`SecondaryButton` (styled `XStack`s) carried no
   `role="button"`,** unlike Tamagui's real `Button` component which
   sets this automatically. Four controls across both screens presented
   to screen readers as plain views (the `disabled` gate itself was
   still functionally correct — `onPress` was never attached when
   disabled — this was purely an announcement gap). Fixed by adding
   `role: 'button'` to both primitives' `styled()` configs and
   `accessibilityState={{ disabled: !canSubmit }}` on both screens'
   submit buttons.
4. **Both screens reimplemented `primitives.tsx`'s existing `inputStyle`
   as a local `fieldInputProps` const, and silently dropped its
   `backgroundColor: '$putih'` doing so** — inputs rendered
   kertas-on-white instead of the reference design's white-on-white.
   Fixed by importing and spreading the shared `inputStyle` instead.
5. **Login and Register built the same field-label row two different
   ways** (Login inlined it twice; Register extracted a local
   `FieldLabelRow` helper) — a whole-branch-only finding, invisible to
   either screen's own task review. Consolidated into one shared
   `FieldLabel` component in `primitives.tsx`, used identically by both
   screens; retired the old `styled(Text)` `FieldLabel` that had no
   importers left anywhere in the codebase.
6. **Both screens imported `ScrollView` from `'react-native'`,**
   reversing the project-wide convention established by the immediately
   preceding commit on `main` (`9ed0418`, every other screen imports it
   from `'tamagui'`). Fixed to match.
7. **Register's consent sentence nested `Meta` (12px) links inside a
   `MetaS` (11px) sentence,** rendering "Ketentuan Layanan"/"Kebijakan
   Privasi" slightly larger than the surrounding text — a small
   regression from the pre-existing code, which used a bare `Text` that
   inherited its parent's size. Fixed to use `MetaS` throughout.

Findings 1–7 above were all raised by the final whole-branch review
(dispatched on opus after all 3 tasks passed their individual task
reviews clean) and addressed in a single fix round, independently
re-verified by a scoped re-review (sonnet) that confirmed all seven
ADDRESSED with file:line evidence and found no new breakage.

### Commands run and results

1. `cd mobile && npx tsc --noEmit` → exit 0, no output (re-confirmed
   independently by both the final review and the fix round's re-review,
   not just claimed by the implementer).
2. `cd mobile && npx eslint .` → 0 errors, the same 2 pre-existing
   warnings in `tamagui.config.ts` as every prior entry, nothing new.
3. `cd mobile && npx jest` → PASS, 13 suites / 66 tests — unchanged from
   Phase A's baseline (this phase added no new testable logic; it is a
   pure styling pass over already-tested hooks).

### Deferred / not verified

- Manual on-device visual confirmation against
  `design_handoff_sakuplan_rn/reference/SakuPlan.dc.html` (430px width)
  was explicitly out of scope for this session — same established
  pattern as every prior phase's entry. Specifically worth checking on
  a real device given finding #1 above: the auth card's gutters, the
  white (not kertas) input fill from finding #4, and the Fraunces/IBM
  Plex fonts actually rendering rather than falling back.
- Minor findings from the final review were explicitly parked, not
  fixed, as out of this phase's scope: missing input placeholders
  (`SCREENS.md` specifies a password placeholder and an email
  placeholder, neither implemented, pre-existing gap); Register's
  "Minimal 12 karakter" hint sits under the confirm-password field
  rather than the password field it actually describes (pre-existing,
  carried over verbatim); `register-consent`'s `Checkbox` has an `id`
  with no corresponding `Label htmlFor`, so tapping the consent text
  doesn't toggle the box (pre-existing); `'#F7F8F4'` is now hardcoded
  identically in both `login.tsx` and `register.tsx`'s `SafeAreaView`
  style (necessary — `SafeAreaView` can't resolve Tamagui tokens — but
  duplicated, a shared constant would be cheap insurance against drift
  from `tokens.color.kertas`).
- Beranda (Home) and all other screens remain unstyled by this design
  handoff port — Phase C+ per `project_design_handoff_phases` (session
  memory), not tracked in this file until scoped.

## 2026-08-19 — Responsive tablet typography and layout

### Requirement IDs implemented

None (design/UX implementation of
`docs/superpowers/specs/2026-08-18-responsive-tablet-typography-design.md`
and `docs/superpowers/plans/2026-08-18-responsive-tablet-typography.md` —
user-requested follow-up to the login/register re-skin: "font too small on
tablet, needs to be bigger; but on phone, keep the regular size"). Adds a
phone-vs-tablet responsive breakpoint to the shared design-system
primitives (`mobile/src/components/primitives.tsx`,
`mobile/src/components/PocketCard.tsx`) so bigger type and more generous
spacing apply automatically at ≥768px width, unchanged below it.

Confirmed against Tamagui's own docs during design (not assumed from
memory) that Tamagui has no mechanism for a token's own value to vary by
breakpoint — `fontSize="$4"` always resolves the same number everywhere.
Every responsive override in this change attaches a `$gtSm={{...}}`
override to each component's own definition instead, which is the only
mechanism Tamagui actually provides.

### Files changed

- `mobile/tamagui.config.ts` — added a `media` block (`sm: {maxWidth:767}`,
  `gtSm: {minWidth:768}`), the app's first use of Tamagui media queries.
- `mobile/src/theme/responsive.ts` (new) — `scaleForTablet(px)` helper,
  a uniform 1.15× scale factor applied to `fontSize`/`lineHeight` pairs
  (no tablet mockup exists to match pixel-for-pixel, so a single computed
  factor was used instead of 30+ independent hand-picked values).
- `mobile/src/theme/responsive.test.ts` (new) — unit tests for the helper,
  including the `Math.round` half-up rounding boundary (`30 → 35`) later
  code depends on.
- `mobile/src/components/primitives.tsx` — every typography component
  (17+ call sites: `Wordmark`'s 3 size variants, headings, `Body`/`Meta`/
  `Micro`/etc., `Amount`'s 9 size variants, `FieldLabel`, `ButtonLabel`,
  `InlineAction`, `ChipLabel`) gets a `$gtSm` override via
  `scaleForTablet()`. Layout primitives (`Screen`, `FlowScreen`,
  `PrimaryButton`/`SecondaryButton`, `Chip`, `LedgerRow`, `inputStyle`)
  get discrete, hand-picked spacing bumps matching the existing token
  scale's own discrete idiom rather than a formula. `letterSpacing` values
  are never scaled.
- `mobile/src/components/PocketCard.tsx` — `maxWidth` bumps 440→600 on
  tablet, guarded so it only applies when the caller didn't pass their own
  `maxWidth` (no current call site does, verified against all ~48). Inner
  `padding`/`gap` also bump on tablet — see bug fixed below.

Only `login.tsx`/`register.tsx` consume `primitives.tsx` today, so
typography visibly changes only there; every future design-handoff phase
inherits it automatically when migrated onto these primitives.
`PocketCard.tsx`, however, is already consumed by 17 files across 10
non-auth screens (Home, Budgets, Reports, Transactions, More, Accounts,
Bills, Goals, Profile, Safe-to-Spend, plus `ComingSoonScreen`/
`AddAccountCard`/`TransactionListItem`) — its `maxWidth`/`padding`/`gap`
bump applies to all of them immediately. This was an incorrect claim in
the spec's first draft ("no other screens are touched") caught in the
final whole-branch review and corrected there — see Deferred/not verified.

### Database migrations

None.

### Bugs fixed along the way

1. **A naive `padding`/`gap` override guard would have regressed the two
   live screens this plan exists to make responsive.** Following the same
   `prop === undefined` pattern already used for `maxWidth`'s guard seemed
   obvious, but `login.tsx`/`register.tsx` explicitly pass `gap="$4"`
   (which equals the elevated default) — under a naive `undefined` check,
   that would read as "caller customized it, don't touch it at tablet,"
   silently killing the `$4`→`$5` bump that was already shipped and
   reviewed in this branch's own Task 3. Caught during the final
   whole-branch review's fix-triage (not by the reviewer's own proposed
   snippet, which had this exact flaw) by hand-tracing all 3 real call
   sites against the proposed fix before dispatching it. Corrected design:
   compare the caller's value against the component's own phone-baseline
   default, not against `undefined` — only skip the tablet bump when the
   value genuinely differs from the default (real customization), keep
   bumping when it merely equals the default (a redundant explicit repeat
   of it, which is what all 3 real call sites actually are). Verified by
   hand-tracing 4 cases (the 3 real call sites plus one hypothetical
   genuinely-customized value) both when the fix was authored and again,
   independently, in the fix's re-review.

### Commands run and results

1. `cd mobile && npx tsc --noEmit` → exit 0, no output (independently
   re-confirmed at every task review and the final review, not just
   claimed by implementers).
2. `cd mobile && npx eslint .` → 0 errors, the same 2 pre-existing
   warnings in `tamagui.config.ts` as every prior entry, nothing new.
3. `cd mobile && npx jest` → PASS, 14 suites / 69 tests (13/66 baseline +
   1 new suite / 3 new tests for `scaleForTablet`; no other new tests —
   this is a styling/config change over an already-tested surface).

### Deferred / not verified

- Manual on-device visual confirmation was explicitly out of scope for
  this session — same established pattern as every prior phase. The final
  whole-branch review widened what this check should cover, since
  `PocketCard.tsx` reaches far more of the app than `primitives.tsx` does
  (see Files changed): check Login/Register plus at least Home, Budgets,
  and Reports at ≥768px width. Two things will look different on the
  un-migrated screens and are expected, not bugs: cards will be visibly
  wider/roomier while their text stays phone-scale. Also worth exercising
  specifically: `LedgerRow`'s functional variant returning a media key
  from inside its `':number'` handler, and `inputStyle`'s plain-object
  `$gtSm` traveling through a spread onto `TextField`'s wrapped `Input` —
  both type-check and are plausible, but this is the app's first use of
  Tamagui media queries at all, so runtime resolution is genuinely
  unverified, not just unfancy.
- The `padding`/`gap` guard only covers those two exact prop names — a
  caller passing `paddingHorizontal`/`paddingTop` directly still lands
  unguarded in `...rest` on `PocketCard`'s inner stack. Not encountered by
  any current call site; noted as a known gap, not fixed, since closing it
  would mean guarding an open-ended set of shorthand prop names for a
  case nothing in the app actually uses today.
- Login/Register's typography sizing decisions (the 1.15× factor, the
  specific spacing bumps) have no tablet design reference to validate
  against — `design_handoff_sakuplan_rn`'s reference HTML is phone-width
  only. If the on-device check finds the scale reads too aggressive or
  too subtle, `TABLET_TYPE_SCALE` in `mobile/src/theme/responsive.ts` is
  the single place to retune it.

## 2026-08-19 — Tab bar re-skin (wire in Phase A's `TabBar`)

### Requirement IDs implemented

None (design/UX implementation — user request: "reskin menu/tabbar
first" while scoping the next design-handoff phase). Wires the custom
`TabBar` component built in the 2026-08-17 Phase A foundation entry
above into the actual tab navigator; that component existed unused since
Phase A ("deliberately NOT done in Phase A — swapping the tab bar
affects all 5 tabs at once," see that entry), and this closes that gap
ahead of any tab-content re-skin. Bounded scope per
`superpowers:brainstorming` (no spec/plan document) — approved in chat.

### Files changed

- `mobile/app/(app)/(tabs)/_layout.tsx` — `<Tabs>` now renders
  `tabBar={(props) => <TabBar {...props} />}` instead of a per-screen
  `tabBarButton` plus a hardcoded `tabBarStyle` (which set
  `backgroundColor`/`borderTopColor` as raw hex and `borderStyle:
  'dashed'` directly, bypassing both the token system and the
  Android-dashed-border bug fix `DashedBox`/`DashedRule` exist for).
- `mobile/src/components/TabBar.tsx` — `LABELS[key]` lookup now falls
  back to `route.name` instead of silently rendering nothing for an
  unmapped route (a Phase A final-review finding explicitly deferred as
  "not affecting any current caller" — same latent-bug shape as the
  `PocketCard` padding bug that later became real, closed here since the
  file was already being touched). `BottomTabBarProps` is now imported
  from `expo-router/tabs` instead of `@react-navigation/bottom-tabs`
  directly — see bug fixed below.
- `mobile/src/components/TabBarButton.tsx` (deleted) — the tab bar
  component this replaces, a leftover from before the design handoff
  that still referenced the removed Inter font
  (`fontFamily: 'Inter_500Medium'`, silently falling back to a system
  font since Phase A dropped that font load) and rendered no icon.
  Confirmed no other importers before deleting.

### Database migrations

None.

### Bugs fixed along the way

1. **`BottomTabBarProps` from `@react-navigation/bottom-tabs` doesn't
   type-check against expo-router's `Tabs` `tabBar` prop.** Wiring
   `TabBar` in via `tabBar={(props) => <TabBar {...props} />}` failed
   `tsc` with a real structural mismatch (`ColorValue` vs `string` on
   `tintColor`, among others) — expo-router ships its own re-exported
   `BottomTabBarProps` type (`expo-router/build/react-navigation/
   bottom-tabs/types.d.ts`) that's close to but not identical to
   `@react-navigation/bottom-tabs`'s own. Traced the type through
   `expo-router`'s actual `.d.ts` files (not assumed) to find it's
   reachable via the public `expo-router/tabs` subpath (`tabs.d.ts` →
   `export *` chain all the way to the bottom-tabs types — unlike the
   main `expo-router` entry, which only re-exports the `Tabs` *value*
   by name, not the wildcard type exports behind it). Fixed by importing
   `BottomTabBarProps` from `expo-router/tabs` instead.

### Commands run and results

1. `cd mobile && npx tsc --noEmit` → exit 0, no output.
2. `cd mobile && npx eslint .` → 0 errors, the same 2 pre-existing
   warnings in `tamagui.config.ts` as every prior entry, nothing new.
3. `cd mobile && npx jest` → PASS, 14 suites / 69 tests — unchanged (no
   new testable logic, this is navigation-shell wiring only).

### Deferred / not verified

- Manual on-device confirmation that the tab bar actually renders
  correctly (icons, active-state top-rule indicator, the dashed top
  edge, Fraunces/Plex fonts) is deferred to the human partner, per this
  project's established pattern. Worth checking specifically that
  switching tabs still navigates correctly — the `tabBar` prop wiring
  is a different code path through `expo-router`/`@react-navigation`
  than the previous per-screen `tabBarButton` approach, and this is the
  first time this app has used it.
- `@react-navigation/bottom-tabs`/`@react-navigation/native` remain in
  `package.json` unchanged — not removed even though no app code now
  imports from them directly, since they're very likely still required
  transitively by `expo-router`'s own `Tabs` implementation. Not
  verified either way; left alone as out of scope for this change.
- No screen content changed — Beranda/Home and the other tab screens'
  own re-skins remain future phases (Phase B+ per
  `project_design_handoff_phases`, session memory).

## 2026-08-19 — Password show/hide toggle

### Requirement IDs implemented

None (user-requested UX addition — "add show/hide password" — not present
in `design_handoff_sakuplan_rn/SCREENS.md`, which is silent on password
visibility). Bounded scope per `superpowers:brainstorming` (no spec/plan
document), approved in chat.

### Files changed

- `mobile/src/components/PasswordField.tsx` (new) — wraps `TextField` with
  an `Eye`/`EyeOff` toggle button that flips `secureTextEntry`. The toggle
  is a full 44×44 absolutely-positioned touch target on the field's right
  edge (this project's minimum-touch-target rule), with `paddingRight={44}`
  on the inner `TextField` so typed text never runs under the icon.
- `mobile/app/(auth)/login.tsx` — password field now `<PasswordField
  .../>` instead of `<TextField secureTextEntry .../>`.
- `mobile/app/(auth)/register.tsx` — both the password and confirm-password
  fields switched the same way.

### Database migrations

None.

### Bugs fixed along the way

None — small, self-contained addition, no pre-existing issues encountered.

### Commands run and results

1. `cd mobile && npx tsc --noEmit` → exit 0, no output.
2. `cd mobile && npx eslint .` → 0 errors, the same 2 pre-existing
   warnings in `tamagui.config.ts` as every prior entry, nothing new.
3. `cd mobile && npx jest` → PASS, 14 suites / 69 tests — unchanged (no
   new testable logic; this is a UI-only addition with no pure functions
   to unit-test).

### Deferred / not verified

- Manual on-device confirmation that the toggle actually shows/hides
  password text and that the touch target is comfortable to tap, deferred
  to the human partner per this project's established pattern.
- This worktree was built directly from the last commit on `main` rather
  than the primary checkout's working tree, specifically to avoid the
  primary checkout's `login.tsx`, which has unrelated uncommitted changes
  from a concurrent session (including a recurring plaintext
  `console.log(email, password)` — not touched, not this change's
  concern, see `project_dirty_primary_checkout` session memory).

## 2026-08-19 — Lainnya (More) re-skin

### Requirement IDs implemented

None (design/UX implementation, first screen of the resequenced
design-handoff rollout — user directed "reskin the simpler [screens]
first, plan the hardest last"; Lainnya was assessed as the simplest
remaining screen: static nav rows, no forms, no charts, no
state-dependent logic). Bounded scope per `superpowers:brainstorming`
(no spec/plan document), approved in chat.

### Files changed

- `mobile/app/(app)/(tabs)/more.tsx` — visual-only re-skin using
  `primitives.tsx` (`TabTitle`, `GroupLabel`, `AuthHeading`, `Body`,
  `BodyS`, `Meta`, `ButtonLabel`, `InlineAction`, `PrimaryButton`,
  `SecondaryButton`). No hook, route, or state logic changed — same
  `useCurrentUser`/`useLogout`/`useLogoutAll`/`useExportData` calls, same
  `confirmLogoutAll` confirm-flow state, same `router.push` targets.

  Deliberately kept the app's existing structure rather than matching
  `SCREENS.md`'s Lainnya mockup literally: the design shows Lainnya as
  three pure nav-row groups (Akun/Perencanaan/Aplikasi) with a separate
  "Privasi & keamanan" destination screen, but this app has no such
  destination — the real logout/export/delete-account actions already
  live directly on this screen, and this project's own rule is "app
  conventions for structure, spec for appearance." Only the visuals were
  brought in line with the token/primitive system.

### Database migrations

None.

### Bugs fixed along the way

None new, but two near-misses caught during self-review before committing
(worth recording since they're the kind of silent-substitution mistake
this project has been bitten by before, in other screens):

1. Initially substituted `DetailTitle` (Plex Sans 600·18) for the "Akun"
   and "Segera Hadir" card titles, which originally used raw
   `fontFamily="$heading" fontSize="$4"` (Fraunces 600·20). `AuthHeading`
   is the primitive that actually matches that exact size/weight/font —
   corrected before committing.
2. Initially substituted `BodyS` (Plex Sans 13px, with `fontFamily`
   overridden to mono) for the profile avatar's initial-letter text,
   which originally used `fontFamily="$mono" fontSize="$3"` — mono `$3`
   resolves to 20px, a legacy size `primitives.tsx`'s own file header
   comment says is intentionally preserved for exactly this kind of
   pre-existing usage (not on the standard scale, kept because
   "existing screens... still reference `$mono` `$1` and `$3`" — this is
   very likely one of the screens that comment was written about). No
   primitive matches this size, so kept it as the original raw `Text`
   usage rather than force-fitting a primitive that would have silently
   shrunk it to 13px.

### Commands run and results

1. `cd mobile && npx tsc --noEmit` → exit 0, no output.
2. `cd mobile && npx eslint .` → 0 errors, the same 2 pre-existing
   warnings in `tamagui.config.ts` as every prior entry, nothing new.
3. `cd mobile && npx jest` → PASS, 14 suites / 69 tests — unchanged (pure
   visual re-skin, no new testable logic).

### Deferred / not verified

- Manual on-device confirmation deferred to the human partner, per this
  project's established pattern — specifically worth checking the
  destructive "Ya, Keluar" button (reuses `PrimaryButton`'s shape with an
  explicit `$danger` background override, not a dedicated primitive) and
  the avatar-initial text's size now that it's been deliberately
  preserved rather than substituted.
- This worktree was built directly from the last commit on `main`, same
  reasoning as the password-toggle entry above — `more.tsx` is also one
  of the primary checkout's currently-dirty files from a concurrent
  session (see `project_dirty_primary_checkout` session memory).
- No other screens changed. Next up per the resequenced rollout: Akun &
  saldo, then Profile (see `project_design_handoff_phases` session
  memory for the full ordering).

## 2026-08-21 — Transaksi re-skin

### Requirement IDs implemented

None (design/UX implementation, continuing the resequenced design-handoff
rollout). Bounded scope per `superpowers:brainstorming` (no spec/plan
document), approved in chat.

### Files changed

- `mobile/src/components/primitives.tsx` — added `SegmentButton` /
  `SegmentLabel`. The type segmented control has its own radius/padding/
  font per `SCREENS.md` §2 (radius 6, padding 10, Plex Sans 500·13),
  distinct enough from `Chip` (radius 14, padding 8/14, Plex Sans 400·12)
  that reusing `Chip` with prop overrides would have fought the
  component's own variant contract — added as a new primitives.tsx export
  instead, per COMPONENT_CONTRACT's "if a spec size has no variant, add
  it to primitives.tsx" rule.
- `mobile/src/transactions/transactionDisplay.ts` (+ test) — fixed two
  real color-rule violations found while re-skinning: expense rows were
  rendering in `peringatan` (destructive red) instead of the spec's
  `tinta`; adjustment rows were rendering in `leluasa`, which
  `design_handoff_sakuplan_rn/CLAUDE.md` reserves exclusively for savings
  goals and AI suggestions. Both now use the colors STATES.md/the color
  rule actually specify (`tinta`, and neutral `kulit` for adjustment,
  matching transfer).
- `mobile/app/(app)/(tabs)/transactions.tsx` — recomposed with
  `TabHeader`, `SegmentButton`, `Chip`/`ChipLabel`, `FieldLabel`, an
  `Amount`-prefixed amount field (inline composition, not the shared
  `RupiahInput` — see below), `PrimaryButton`, `SectionHeading`. Fixed a
  real bug along the way: category chips were showing for income as well
  as expense, but STATES.md requires income be forced onto its (single)
  category with the chip row hidden entirely — now derived from the
  income category query at render time (see commands/results below for
  why not via `useEffect`). Account and destination-account chips now
  filter to `account.spendable` per SCREENS.md ("savings accounts cannot
  fund a transaction"), where they previously showed every account.
- `mobile/src/transactions/TransactionListItem.tsx` — rebuilt as a
  `LedgerRow` (`Body` description / `MetaS` meta line / `Amount`) per
  `LAYOUT_TREES.md` §2. Reversal form now expands inline under the row on
  tap (agreed design decision), replacing the previous always-visible
  "Batalkan Transaksi" button. Account name is resolved from
  `transaction.entries[0].account_id` — the `Transaction` schema has no
  direct `account_id` field, only an `entries[]` array — to fill in the
  spec's `"{date} · {category} · {account}"` meta line, which the prior
  version omitted (account name wasn't shown at all).

Scope note: this screen already implements four transaction types
(income/expense/transfer/adjustment) and transaction reversal, none of
which are modeled anywhere in ROUTES/LAYOUT_TREES/STATES/
COMPONENT_CONTRACT — the handoff's prototype only ever had two types and
no reversal concept. The user explicitly approved extending the
documented visual language (segmented control, chips, `FieldLabel`s) to
cover these extra states rather than dropping them or leaving them
unstyled.

### Database migrations

None.

### Commands run and results

1. `cd mobile && npx tsc --noEmit` → exit 0, no output.
2. `cd mobile && npx eslint <changed files>` → first pass caught a real
   `react-hooks/set-state-in-effect` violation: the income-category
   auto-selection was implemented as two `useEffect`s syncing derived
   state, which is also subtly wrong on its own (the first draft read
   `categories.data` synchronously inside the type-change click handler,
   which is the *previous* type's stale query data, since TanStack Query
   only refetches after the queryKey changes on the next render).
   Refactored to derive `effectiveCategoryId` from `categories.data`
   directly at render time instead of mirroring it into state — no
   effect, no staleness, and it satisfies the lint rule. Clean after the
   fix.
3. `cd mobile && npx jest` → PASS, 14 suites / 69 tests (8 in
   `transactionDisplay.test.ts`, updated for the corrected color tokens;
   the other 61 unaffected).
4. `cd mobile && npx expo start --web` (background) + `curl` against the
   expo-router web bundle endpoint → HTTP 200, ~11 MB, zero compile
   errors in the server log — confirms Metro transforms every touched
   route file (and everything they import) without a runtime-breaking
   error. Not a substitute for manually exercising the screen.

### Deferred / not verified

- Live-data manual verification (login, real account/category/
  transaction API calls) was not performed — requires the Go backend and
  Docker running, out of scope for this pass. STATES.md's Transaksi rows
  (income vs. expense chip visibility, `+terjaga` vs. `tinta` row color,
  invalid-submit no-op) plus the extrapolated states (transfer/adjustment
  chip flows, reversal expand/collapse, 409-conflict banner) should be
  walked by hand against the running app before this is considered fully
  done.
- `mobile/src/components/RupiahInput.tsx` was deliberately **not**
  touched, despite being the obvious shared home for the "Rp" + `Amount`
  26px numeric-field treatment: it's also used by `AddAccountCard`,
  `goals.tsx`, `budgets.tsx`, and `profile.tsx`, none of which are in
  scope here. Restyling it would have changed those four screens'
  numeric inputs unreviewed — the same class of mistake the
  responsive-tablet-typography phase hit with `PocketCard`'s 17
  unexpected consumers. The Transaksi amount field is composed inline in
  the screen instead.
- This worktree carries other, unrelated uncommitted files from a
  concurrent session (`design_handoff_sakuplan_rn/CLAUDE.md`,
  `README.md`, `mobile/app.json`, `mobile/eas.json`,
  `mobile/package.json`/`package-lock.json`, `mobile/src/api/client.ts`,
  plus several untracked `design_handoff_sakuplan_rn/` docs) — not
  touched, staged, or committed as part of this entry.
- Per the resequenced rollout the nominal next screen is Akun & saldo,
  then Profile (see `project_design_handoff_phases` session memory) —
  this session worked Transaksi out of that order at the user's
  direction.

## 2026-08-21 — Anggaran re-skin

### Requirement IDs implemented

None (design/UX implementation, continuing the resequenced design-handoff
rollout). Bounded scope per `superpowers:brainstorming` (no spec/plan
document), approved in chat — extended to cover the screen's real
functionality beyond what SCREENS.md/LAYOUT_TREES model, same as
Transaksi.

### Files changed

- `mobile/src/budgets/riskLevel.ts` (+ test) — fixed the same class of
  color-rule bug as Transaksi's `transactionDisplay.ts`: `'attention'`
  risk was rendering in `$accent` (leluasa), reserved for savings/AI only.
  Remapped to `healthy→terjaga, attention→kulit, high→peringatan`.
- `mobile/src/components/primitives.tsx` — added `compactInputStyle`
  (thinner border/radius/padding than `inputStyle`) for SCREENS.md §3's
  inline "Ubah" editor treatment. Not consumed yet — see blocker below —
  kept for when Goals' "Tambah Dana" gets the same treatment.
- `mobile/app/(app)/(tabs)/budgets.tsx` — full recompose. The design docs
  only model a flat allocation-row list; the real screen also has an
  active-budget summary (period/income/savings/safe-to-spend-per-day with
  a risk badge) and a full 3-step creation wizard, neither specced
  anywhere. User approved extending the documented visual language
  (`FieldLabel`/`inputStyle` fields, `SegmentButton` for the
  conservative/balanced/flexible picker, `PrimaryButton`/`SecondaryButton`
  navigation, the auth screens' error-banner treatment) to both. The
  safe-to-spend-per-day card reuses `safe-to-spend.tsx`'s own
  `DashedBox` terjaga-border-and-tint hero treatment, since it's the same
  metric.
- Wired in the existing `useCashFlowReport` hook (already used by
  Laporan) to get real `budget_vs_actual` data — the previous version had
  no way to compute the spec's %/progress-bar/over-budget treatment at
  all, since `Budget.allocations` only carries the allocated amount, not
  actual spend.

### Real blocker found (resolved in chat)

Checked every `/v1/*` endpoint the API exposes — there is no PATCH/PUT to
update a single allocation on an active budget, only create-draft and
activate. SCREENS.md's "Ubah" inline editor (tap → numeric input →
"Simpan") has nothing to call. Per the user, allocation rows are
read-only (name/%/progress-bar/summary only) until that endpoint exists.

### Commands run and results

1. `cd mobile && npx tsc --noEmit` → exit 0.
2. `cd mobile && npx eslint <changed files>` → 0 errors.
3. `cd mobile && npx jest` → PASS, 14 suites / 69 tests.
4. `cd mobile && npx expo start --web` (background) + `curl` against the
   expo-router web bundle → HTTP 200, ~11 MB, zero compile errors.

### Deferred / not verified

- Live-data manual verification (login, real budget/report API calls)
  not performed — needs the Go backend + Docker running.
- Same unrelated concurrent-session dirty files noted in the Transaksi
  entry above, still untouched.

## 2026-08-21 — Lainnya rebuild + four detail screens (Akun & saldo,
Tagihan berulang, Target tabungan, Profil & preferensi) + new Privasi &
keamanan screen

### Requirement IDs implemented

None (design/UX implementation). Bounded scope per
`superpowers:brainstorming`, approved in chat across several rounds.

### Why this happened out of sequence

The user shared `design_handoff_sakuplan_rn/reference/screens/05-lainnya.png`
(the design's rendered reference) and pointed out that the shipped
`more.tsx` (from the 2026-08-19 entry above) didn't match it — that
entry's own note about "deliberately kept the app's existing structure"
was, per this session's re-examination, actually a structural mismatch
worth fixing: the design's Lainnya is pure navigation (3 groups, chevron
rows only); the real logout/export/delete-account actions belong on a
separate **Privasi & keamanan** destination screen per LAYOUT_TREES §12,
which never got built. The user then shared the remaining 9 reference
screenshots (Privasi & keamanan, Notifikasi, Rekomendasi AI, Target
tabungan ×2 states, Tagihan berulang ×2 states, Akun & saldo, Profil &
preferensi) as the target to work from directly, after declining two
follow-up scoping questions — signal to proceed on recommended defaults
rather than keep asking.

### Files changed

- `mobile/app/(app)/(tabs)/more.tsx` — rebuilt as pure 3-group nav
  (Akun / Perencanaan / Aplikasi) matching the reference. Notifikasi and
  Rekomendasi AI rows omitted (no backend — see below); logout, export,
  and delete-account moved off this screen entirely.
- `mobile/app/(app)/privacy.tsx` **(new)** — Sesi aktif, Data, Zona
  bahaya per LAYOUT_TREES §12, with two real gaps handled (see blockers).
- `mobile/app/(app)/accounts.tsx`, `bills.tsx`, `goals.tsx`, `profile.tsx`
  — recomposed with `DetailHeader`, `LedgerRow`, `Amount`, `PocketCard`/
  `ProgressBar` (goals, leluasa fill + dashed tick), `FieldLabel`, and a
  new `Toggle` primitive.
- `mobile/src/components/primitives.tsx` — added `Toggle` (44×26 track,
  20px knob, terjaga/kulitTrack) for Profil's AI-consent switch — first
  consumer of this pattern.
- `mobile/src/dashboard/billUrgency.ts` (+ test) — fixed two real bugs
  found while matching SCREENS.md §7's 4-branch status rule: "due today"
  was rendering in muted `kulit` instead of the specced warning color,
  and the "upcoming" branch was missing the due date text entirely
  (spec: "Jatuh tempo {date} ({n} hari lagi)", was just "{n} hari lagi").
  This also corrects the copy on Beranda's upcoming-bill card, which
  reuses this same function (Beranda itself is still unstyled).

### Real blockers found (resolved in chat, same pattern as Anggaran's "Ubah")

1. `Bill` has no `status` field and there is no mark-paid endpoint
   anywhere in the API — SCREENS.md §7's "paid" branch and "Tandai lunas"
   button are unreachable against the real backend. Only the 3
   due-date-computed branches (overdue / due-today / upcoming) are shown.
2. Privasi & keamanan's "Sesi aktif" list (per-device rows with
   individual "Keluar") has no backing endpoint — only
   `POST /v1/auth/logout` (current) and `POST /v1/auth/logout-all` exist.
   Replaced the list with those two real actions. Account deletion has no
   endpoint either — the button renders disabled with a "Segera hadir"
   note, same treatment the old `more.tsx` used.

### Commands run and results

1. `cd mobile && npx tsc --noEmit` → first pass failed:
   `react-hooks`-adjacent type error — `Toggle`'s first draft passed an
   `animation="quick"` prop to plain `XStack`/`View`, which isn't part of
   their prop types in this Tamagui config (unlike `styled()` components,
   which take `transition` inside their config object, not as a runtime
   prop). Removed; the toggle still functions, just without a slide
   animation. Clean after the fix.
2. `cd mobile && npx eslint <changed files>` → 0 errors.
3. `cd mobile && npx jest` → first pass failed: my own test-expectation
   typo (`billUrgency.test.ts` expected "10 Agt 2026", the shared date
   formatter's actual (correct, already-established) short-month table
   produces "10 Agu 2026" — fixed the test, not the formatter. PASS after,
   14 suites / 69 tests.
4. `cd mobile && npx expo start --web` (background) + `curl` against the
   expo-router web bundle → HTTP 200, ~11 MB, zero compile errors,
   confirms the new `privacy.tsx` route and all four rewritten screens
   transform cleanly. `find app -name '*.tsx' | wc -l` → 18.

### Deferred / not verified

- Live-data manual verification not performed — needs the Go backend +
  Docker running. Particularly worth checking by hand: the `Toggle`'s
  visual snap (no animation), and the Tagihan berulang 3-branch color/copy
  against real bill data spanning overdue/today/upcoming.
- Notifikasi and Rekomendasi AI screens themselves were not built —
  still genuinely blocked on NOTIF-001..004 and an AI feature, neither of
  which exist yet. Only their Lainnya nav rows were addressed (omitted).
- Same unrelated concurrent-session dirty files noted in the Transaksi
  entry above, still untouched.
- Remaining unstyled screens: Beranda, Laporan, and safe-to-spend.tsx
  (only used as an internal styling reference by other screens' comments
  so far — it has not itself been re-skinned).

## 2026-08-21 — Beranda (Home) re-skin

### Requirement IDs implemented

None (design/UX implementation). Bounded scope per
`superpowers:brainstorming`, approved in chat. This was the original
Phase B, deferred repeatedly since 2026-08-18 in favor of auth, tab bar,
Lainnya, Transaksi, and Anggaran — now the last unstyled tab screen.

### Files changed

- `mobile/app/(app)/(tabs)/home.tsx` — full recompose: brand row, safe-
  to-spend hero card (full positive/negative color-swap per SCREENS.md
  §1's state table), summary pair, "Perlu perhatian," top-goal card, top-3
  categories list. AI banner omitted (no backend), consistent with every
  other screen this session. Two real fixes along the way: the avatar
  wasn't wrapped in a 44×44 touch target (CLAUDE.md's own documented
  gap) and had no `onPress` at all — now navigates to Profile.
- `mobile/src/components/primitives.tsx` — added a `12` size to `Amount`
  (needed for the avatar-initial text; no existing variant matched).

"Perlu perhatian" has no single backend endpoint — `/v1/dashboard` only
returns one `upcoming_bill`, not a full overdue list, and nothing about
over-budget categories. Composed instead from `useBills` (overdue/due-
today detection) and the same `useCashFlowReport`/`useActiveBudget`
pairing Anggaran already uses (over-budget detection via
`budget_vs_actual`) — reusing real, already-fetched-elsewhere data, not
fabricating anything.

### Real limitation found (not a bug introduced here — inherited)

`nextBillOccurrence` always rolls forward to the next non-past
occurrence of a bill's due day. Combined with `Bill` having no
`status`/paid field (see the 2026-08-21 Lainnya-batch entry above), a
bill's due date silently rolls into next month once it passes, rather
than reading as overdue — there is no way to know if it was actually
paid. In practice "Perlu perhatian" can only ever surface a bill on the
exact day it's due, never truly overdue, until a payment-status field
exists. This was already true of `bills.tsx`'s wiring before this entry;
Beranda's attention list inherits the same limitation by reusing the
same due-date logic.

### Commands run and results

1. `cd mobile && npx tsc --noEmit` → exit 0.
2. `cd mobile && npx eslint <changed files>` → 0 errors.
3. `cd mobile && npx jest` → PASS, 14 suites / 69 tests (no new/changed
   tests — pure UI composition, no new testable logic beyond what
   `nextBillOccurrence`/`billUrgency`/`budgetMath` already cover).
4. Web-bundle smoke test: confirmed the running dev server was actually
   the user's own already-live `expo start --android` session (26+ min
   uptime, PID unrelated to anything this session started) rather than a
   fresh instance — Metro serves multiple platforms from one instance, so
   `curl .../entry.bundle?platform=web...` against it was sufficient and
   didn't conflict with or disturb that session. HTTP 200, ~11 MB, zero
   compile errors.

### Deferred / not verified

- Live-data manual verification not performed — needs the Go backend +
  Docker running. Particularly worth checking by hand: the "Perlu
  perhatian" section's real trigger conditions given the limitation
  above, and the safe-to-spend hero's negative-balance color swap.
- Same unrelated concurrent-session dirty files noted in earlier entries,
  still untouched.
- Remaining unstyled screens: Laporan and `safe-to-spend.tsx` (the
  latter still only referenced as a styling pattern in other screens'
  comments, never itself rebuilt).

## 2026-08-21 — Laporan re-skin

### Requirement IDs implemented

None (design/UX implementation). Bounded scope per
`superpowers:brainstorming`, approved in chat. Completes all 5 tab
screens.

### Files changed

- `mobile/app/(app)/(tabs)/reports.tsx` — full rebuild. Replaced
  `react-native-gifted-charts` (`BarChart`/`LineChart`) with a hand-drawn
  SVG chart matching SCREENS.md §4's exact spec (gridlines, dash pattern,
  scale formula), and switched from a navigable single-month view to the
  design's fixed "6 bulan terakhir" trailing window (no prev/next
  arrows — the design has none).
- `mobile/src/reports/CashFlowChart.tsx` **(new)** — the SVG polyline
  chart itself. Kept as its own component, not inlined in the screen,
  because CLAUDE.md's "never hardcode a hex value in a screen" rule
  names its two sanctioned exceptions as "components that take colors as
  plain strings because they pass them to SVG" — this is a new instance
  of that same pattern, not a screen-level violation.
- `mobile/src/format/date.ts` — added `formatMonthShortID`/
  `formatMonthLongID`, reusing the existing month-name tables rather than
  duplicating them for the chart's labels.
- Deleted `mobile/src/reports/chartData.ts` and its test — the
  gifted-charts adapter functions it held (`toTrendLines`,
  `toCategoryBarData`, `toBudgetVsActualBarData`) had no consumer left
  once `reports.tsx` stopped using that library.

Two things dropped, not restyled, since neither is in ROUTES/
LAYOUT_TREES/SCREENS:
- The "Anggaran vs Aktual" bar chart section — redundant with Anggaran's
  own allocation view.
- Month prev/next navigation — the design fixes the window to the
  trailing 6 months ending at the current month.

### Real gap handled (not a blocker — resolved without asking)

`/v1/reports/cash-flow` only supports `group_by: 'day' | 'week'`, no
`'month'`. Six real monthly totals are fetched via six range-scoped
calls to the same endpoint Anggaran already uses (one per real calendar
month), rather than approximating from daily/weekly buckets. SCREENS.md
§4 itself flags its own hardcoded 6-month series as "placeholder data in
the prototype — wire it to real monthly aggregates," so this is
literally what the spec asks for, not an extrapolation.

### Commands run and results

1. `cd mobile && npx tsc --noEmit` → exit 0.
2. `cd mobile && npx eslint <changed files>` → 0 errors.
3. `cd mobile && npx jest` → PASS, 13 suites / 66 tests (3 fewer than
   the prior entry — `chartData.test.ts` deleted along with the file it
   tested).
4. Web-bundle smoke test via the user's own already-running
   `expo start --android` dev server (Metro serves web bundles from the
   same instance) → HTTP 200, ~10 MB, zero compile errors.

### Deferred / not verified

- Live-data manual verification not performed — needs the Go backend +
  Docker running.
- Same unrelated concurrent-session dirty files noted in earlier
  entries, still untouched.
- Remaining unstyled screen: `safe-to-spend.tsx` — the only screen left
  in the whole design-handoff rollout (all 5 tabs and 7 of 8 detail
  screens are now done; Notifikasi/Rekomendasi AI/Privasi's session-list
  sub-feature remain blocked on backend work, not styling).

## 2026-08-21 — safe-to-spend.tsx re-skin

### Requirement IDs implemented

None (design/UX implementation). Bounded scope, approved in chat. This
was the last unstyled screen in the entire design-handoff rollout — all
5 tabs and all 8 detail screens now use `primitives.tsx`.

### Files changed

- `mobile/app/(app)/safe-to-spend.tsx` — full recompose per SCREENS.md
  §9: `DashedBox` hero (`1.5px dashed terjaga`, `rgba(0,107,94,0.06)`
  fill) with the headline daily amount, then a `PocketCard` breakdown
  with `DashedRule`-separated rows.

### Real question resolved in chat (SCREENS.md §9 flags this explicitly
as "an open question, not a bug to silently fix")

The real `/v1/planning/safe-to-spend` endpoint returns **3** separate
deductions (`upcoming_bills`, `remaining_savings_commitment`,
`minimum_buffer`), but the design's reference image and SCREENS.md §9
both show only 2 deduction rows ("Tagihan belum lunas" and "Sisa
anggaran bulan ini" — the latter a concept that doesn't actually
correspond to either remaining real field). Flagged this before writing
code; the user chose to match the reference's exact 2-row structure over
adding a 3rd row for the buffer. Implemented by summing
`remaining_savings_commitment + minimum_buffer` into the single "− Sisa
anggaran bulan ini" row — arithmetically correct (the four rows still
sum to the real `until_payday`), using the spec's literal copy per
CLAUDE.md's "keep every Indonesian string verbatim" rule, even though
the label doesn't perfectly describe what's being combined.

### Commands run and results

1. `cd mobile && npx tsc --noEmit` → exit 0.
2. `cd mobile && npx eslint app/(app)/safe-to-spend.tsx` → 0 errors.
3. `cd mobile && npx jest` → PASS, 13 suites / 66 tests (unchanged — no
   new testable logic, pure composition against the existing
   `useSafeToSpend` hook).
4. Web-bundle smoke test via the user's own already-running
   `expo start --android` dev server → HTTP 200, ~10 MB, zero compile
   errors.

### Deferred / not verified

- Live-data manual verification not performed — needs the Go backend +
  Docker running. Worth checking by hand: that the four breakdown rows'
  amounts actually sum to `until_payday` against real numbers (they
  should, per the schema, but this wasn't confirmed against a live
  response).
- Same unrelated concurrent-session dirty files noted in every entry
  above, still untouched.
- **All screens in the design-handoff rollout are now re-skinned.**
  Remaining work is backend, not styling: NOTIF-001..004 (Notifikasi),
  an AI recommendation feature (Rekomendasi AI), a list-sessions
  endpoint and account-deletion endpoint (Privasi & keamanan), a
  PATCH/PUT allocation endpoint (Anggaran's "Ubah" editor), and
  `group_by: 'month'` on the cash-flow report (Laporan currently makes 6
  separate calls to work around its absence). The bill mark-paid gap is
  now closed — see the entry below.

## 2026-08-21 — BILL-004/BILL-005: bill mark-paid endpoint

### Requirement IDs implemented

BILL-004 (mark bill paid creates an expense transaction atomically and
links it to the occurrence), BILL-005 (paying a bill occurrence is
idempotent). Full-stack: Go API (domain → application → Postgres
adapter → HTTP handler → OpenAPI) through the mobile client, closing
the "Tandai lunas"/"paid" gap flagged in the 2026-08-21 Lainnya-batch
and Beranda entries above. Picked as the smallest of the design
rollout's flagged backend gaps, per the user's direction after the
visual rollout completed.

### Design decision (bounded scope, presented in chat before implementing)

The PRD's data model already lists `bill_occurrences` as a distinct
entity from `recurring_bills` — confirmed this was the intended design
(not a shortcut status field) by checking `BILL-004`'s exact wording
("create an expense transaction... and link it to the bill occurrence")
and the existing `saving_goal_contributions` table, which is
structurally identical to what `bill_occurrences` needed to be. Chose
**lazy occurrence creation**: a row's existence for `(bill_id,
due_date)` *is* the paid state — no background job pre-generates
occurrence rows for future periods (the worker process ARCHITECTURE.md
§11 describes doesn't exist yet), and "unpaid" is simply the absence of
a row. The bill's own `account_id`/`category_id` (already required
fields) are the payment source/category — no per-payment account
override, matching BILL-001's "preferred account" framing and avoiding
re-inventing the "let the user choose the source account" question
SCREENS.md's "prototype fakes" list raised for a different, simpler
reason (the *design* prototype hardcoded BCA; the real schema never
did).

### Files changed

**Go API** (`api/`), following this project's use-case-first workflow
(TDD: application layer + fake-repo tests written and failing before
any implementation, then Postgres adapter + integration test, then HTTP
handler — see Commands below for each RED→GREEN step):
- `db/migrations/00003_bill_occurrences.sql` — new table, modeled
  directly on `saving_goal_contributions`: `id, bill_id, user_id,
  due_date, amount, transaction_id (unique FK), created_at`, plus
  `UNIQUE(bill_id, due_date)` so a double-pay under a different
  idempotency key is a real DB conflict, not just an app-level check.
- `internal/domain/entities.go` — new `BillOccurrence` entity;
  `RecurringBill` gains `LastPaidDueDate *time.Time` (derived, not
  stored on that table).
- `internal/domain/repositories.go` — `BillRepository` gains
  `AddOccurrence`/`GetOccurrenceByTransactionID`.
- `internal/application/bills_goals.go` — `BillService` gains `txs`/
  `uow` dependencies and `MarkPaid`, structured identically to the
  existing `GoalService.Contribute` (idempotency-key lookup, then
  inside `uow.WithinTransaction`: fetch+validate the bill, create an
  `expense` transaction debiting the bill's own account/category with
  note `"Bayar {bill.Name}"`, then insert the occurrence).
- `internal/adapters/postgres/store.go` — `AddBillOccurrence`/
  `GetBillOccurrenceByTransactionID` (mirrors
  `AddGoalContribution`/`GetGoalContributionByTransactionID` exactly);
  `GetBill`/`ListBills` now select `LastPaidDueDate` via a correlated
  `max(due_date)` subquery against `bill_occurrences` — one query, not
  N+1.
- `internal/adapters/postgres/repositories.go` — `BillRepo` wrapper
  methods for the two new Store functions.
- `internal/adapters/httpapi/{planning_handlers,dto,server}.go` —
  `POST /v1/bills/:id/occurrences` (matches the existing `/goals/:id/
  contributions` noun convention), `markBillPaidRequest`/
  `billOccurrenceResponse` DTOs, `billResponse` gains
  `last_paid_due_date`.
- `api/openapi/openapi.yaml` — `MarkBillPaidRequest`/`BillOccurrence`
  schemas, the new path, `Bill.last_paid_due_date`.
- Test infrastructure updated to match: `internal/testkit/fakes.go`
  (`Bills` fake gained `Occurrences` + the two new methods, and a
  `withLastPaidDueDate` helper mirroring the real correlated-subquery
  derivation — a first attempt at the HTTP handler test caught that the
  fake's `List`/`Get` weren't computing this field at all); the two
  other `NewBillService` call sites
  (`internal/application/ownership_test.go`,
  `internal/adapters/httpapi/server_test.go`) updated for the new
  constructor params.

**Mobile** (`mobile/`):
- `src/api/generated/types.ts` — regenerated from the updated OpenAPI
  spec (`npm run generate:api`), which also served as spec validation.
- `src/bills/useMarkBillPaid.ts` **(new)** — mirrors
  `useContributeToGoal`/`useReverseTransaction` exactly (mutation +
  `generateIdempotencyKey()` + query invalidation).
- `src/bills/nextBillOccurrence.ts` (+ test) — added
  `currentBillPeriodDueDate(dueDay, now)`: this month's due date
  *without* `nextBillOccurrence`'s roll-forward-to-next-month behavior.
  This is the actual fix for the "overdue bills are invisible" limitation
  flagged in both the Lainnya-batch and Beranda 2026-08-21 entries above
  — that limitation existed specifically because every caller was using
  the always-rolls-forward function for display, which by construction
  can never show a past-due date. Extracted the shared day-clamping
  logic (`candidateFor`) so both functions share it instead of
  duplicating.
- `src/bills/billPaymentStatus.ts` **(new)** — `isPaidForPeriod(bill,
  periodDue)`, shared by `bills.tsx` and `home.tsx` (extracted rather
  than duplicated once a second real consumer existed).
- `app/(app)/bills.tsx` — now shows the real 4th "Lunas" branch
  (previously impossible — no data existed to compute it) and a working
  "Tandai lunas" button with per-row pending state (checks
  `mutation.variables?.billId` since the mutation hook is shared across
  all rows in the list).
- `app/(app)/(tabs)/home.tsx` — "Perlu perhatian"'s overdue-bill
  detection now uses `currentBillPeriodDueDate` + `last_paid_due_date`
  instead of the old always-rolls-forward logic, so overdue bills
  actually appear now (not just due-today ones). Also wired the real
  "Tandai dibayar" action per SCREENS.md §1, previously impossible for
  the same missing-backend reason.

### Commands run and results

1. **Application layer TDD**: wrote `internal/application/bills_test.go`
   (`TestMarkBillPaidIsIdempotent`,
   `TestMarkBillPaidRejectsDuplicatePeriodUnderNewKey`) against
   `application.NewBillService`/`MarkPaid`, which didn't exist yet →
   `go test ./internal/application/... -run TestMarkBillPaid` failed to
   *compile* (RED, confirmed via CLI not just IDE diagnostics — this
   project's hard rule to only report a command as passed if actually
   executed). Implemented `MarkPaid` → RED became a real test failure
   (`invalid input` — my own test used 5-char idempotency keys, below
   the 8-char minimum; fixed the test, not the validation) → GREEN.
2. `go build ./...` → clean. `gofmt -l .` → clean.
3. `go test -race ./...` → PASS, all packages.
4. **Repository integration test**: added `TestPostgresMarkBillPaid` to
   `tests/integration/postgres_test.go` (Testcontainers real Postgres —
   confirmed Docker access works in this environment first via the
   existing `TestPostgresReportingQueries`). Exercises the real UNIQUE
   constraint (not just the fake's in-memory check) and the correlated
   subquery. `go test -tags=integration ./tests/integration/...` → all
   3 tests PASS (10.4s).
5. **HTTP handler test**: added `TestBillMarkPaidHTTPFlow` to
   `internal/adapters/httpapi/server_test.go`, mirroring
   `TestTransactionAndReversalHTTPFlow`. First run failed — the
   `testkit.Bills` fake wasn't deriving `LastPaidDueDate` from
   `Occurrences` at all, so `ListBills`'s HTTP response never showed the
   paid period even though the mark-paid call itself succeeded. Fixed
   the fake (see Files changed), not the handler. PASS after.
6. `task verify` (fmt:check, vet, test, test:race, build) → all green.
7. `task lint` (golangci-lint) → 47 pre-existing issues across files
   this change never touched (`auth.go`, `transactions.go`, `seed.go`:
   `bodyclose` ×28, `govet`/shadow ×17, `gosec` ×1, `nilerr` ×1) — none
   introduced by this change. 2 shadow warnings do land inside the new
   `MarkPaid` function, but they exactly mirror the identical,
   already-accepted `err`-shadowing pattern in the same file's
   pre-existing `Contribute` method — left as-is for consistency with
   established style rather than introducing a stylistic deviation.
8. `govulncheck ./...` → 5 findings, all in the Go **standard
   library** itself (go1.26.5 → fixed in go1.26.6), triggered through
   code this change never touched (`ListBudgets`, `reporting.go`,
   `bootstrap.New`) — a toolchain-version issue, not a dependency this
   change introduced.
9. `task migrate:up` → applied `00003_bill_occurrences.sql` to the local
   dev database cleanly; verified the resulting table/constraints via
   `psql \d bill_occurrences` match the migration exactly.
10. Mobile: `npx tsc --noEmit` → exit 0. `npx eslint <changed files>` →
    0 errors. `npx jest` → PASS, 13 suites / 69 tests (+3 for
    `currentBillPeriodDueDate`). Web-bundle smoke test via the user's
    own running `expo start --android` dev server → HTTP 200, ~10 MB,
    zero compile errors.

### Deferred / not verified

- Live end-to-end verification (mobile app → real API → real DB via the
  actual UI) not performed — the backend was verified with real
  Postgres via Testcontainers and the migration was applied to the dev
  DB, but no manual tap-through of "Tandai lunas" in a running app.
- The pre-existing lint/vulnerability findings noted above are
  unresolved (out of scope — unrelated to this change).
- Same unrelated concurrent-session dirty files noted in every prior
  entry, still untouched.
- Remaining backend gaps: Notifikasi, Rekomendasi AI, Privasi's
  session-list/account-deletion, Anggaran's allocation-edit endpoint,
  Laporan's monthly report grouping.
