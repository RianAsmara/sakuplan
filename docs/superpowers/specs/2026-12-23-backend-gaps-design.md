# Backend gaps: allocation edit, monthly report, sessions, deletion, notifications, suggestions

The HTTP contract is `api/openapi/openapi.yaml`. This file records the rules the contract cannot express.

## Paid bills in planning (BILL-003, STS-002)

A period with a `bill_occurrences` row is paid. `UpcomingTotal` and `NextDue` must skip a paid
occurrence; `NextDue` moves on to the following one. Otherwise a paid bill is deducted twice from
safe-to-spend: once from the balance, once as an upcoming bill.

## Allocation edit (BUD-003, BUD-004)

- Draft and active budgets only; closed returns 409.
- Expense, non-archived categories only.
- Reuse `validateBudget`; exceeding expected income returns 409 and changes nothing.
- Read, validate and write inside one unit of work, with the budget row locked. Append an audit event.

## Monthly report (RPT-002)

`group_by=month`; buckets start on the 1st, and empty months are filled with zeros.

## Sessions (AUTH-004)

- A session is a refresh-token family. Its public id is `family_id`. `last_active_at` is the live
  token's `created_at`; `created_at` is the family's earliest.
- Access tokens carry the family in a `sid` claim, which decides `current`. Tokens without it still parse.
- Revoking a family that is not the caller's returns 404. IP addresses are not returned.
- An access token already issued stays valid until it expires (15 minutes at most).

## Account deletion (USER-004)

- `confirmation` must be exactly `HAPUS`, and `password` must match the stored hash. A wrong password returns 403,
  not 401, so the app does not treat it as an expired session.
- One transaction: status `deletion_pending`, revoke all sessions, enqueue `account_deletion`, audit.
- Grace period `ACCOUNT_DELETION_GRACE`, default 720h. The app offers no undo.
- The purge job removes the user's financial rows, notifications, suggestions and sessions, then
  anonymizes the `users` row and sets `deleted`. Audit rows stay. It is one transaction, safe to repeat,
  and refuses to run unless the status is `deletion_pending`.

## Jobs (NOTIF-004)

`background_jobs`: kind, unique dedupe_key, payload, status (`queued`, `running`, `succeeded`, `failed`),
attempts, max_attempts, run_at, locked_until, last_error. Claim with `FOR UPDATE SKIP LOCKED`.
Failures back off exponentially; the last attempt leaves the row `failed` for inspection. A job whose
`locked_until` passed is claimable again. `last_error` holds an error class, never financial data.
Runs in `cmd/worker`. Admin retry waits for admin RBAC.

## Notifications (NOTIF-001, NOTIF-002)

In-app inbox. `notifications` has a unique `(user_id, dedupe_key)`, so a rescan never duplicates.
A disabled type is not created. An hourly scan per active user, dates in the user's timezone:

| Type | Fires when | Dedupe period |
| --- | --- | --- |
| bill_reminder | unpaid bill due within `reminder_days` | bill + due date |
| budget_80 | category spent >= 80% and <= 100% of allocation | budget + category |
| budget_exceeded | category spent > allocation | budget + category |
| daily_spending | today's expenses > the day's safe amount before that spending | day |
| goal_behind | contributions < linear plan from creation to target date | goal + month |
| weekly_summary | Monday, covers the previous Monday to Sunday | ISO week |

Messages are Indonesian, one sentence, rupiah as `Rp1.250.000`.
Push and email need provider credentials and are deferred.

## Suggestions (REC-001..007, AI-001..006)

- Basis: average monthly expense per category over the previous three full calendar months. Fewer than
  three months of history divides by the months since the first expense; no history, no suggestions.
- Round the average up to the next 10.000.
- `SPENDING_ABOVE_ALLOCATION`: average > allocation by over 10%, suggest the rounded average.
- `SPENDING_WITHOUT_ALLOCATION`: no allocation, average > 0, suggest the rounded average (`new`).
- `SPENDING_BELOW_ALLOCATION`: average < 50% of allocation, suggest the rounded average.
- Increases are included largest gap first, only while each one still fits the budget on its own.
- Stored in `budget_suggestions`, unique per budget, category and suggested amount, so a dismissed one
  does not come back. Reading regenerates the pending set; stale pending rows become `superseded`.
- Applying runs the allocation-edit path in the same transaction. A non-pending suggestion returns 409.
- Explanation: template by default. AI only with `ai_consent`, a configured key, and quota left
  (20 calls per user per day). `ai_consent_version` and timestamp are recorded when consent turns on.
- The provider receives reason code, category name and the amounts. Nothing else. A custom category name is
  user-written text, so it is sent as "kategori khusus". 5 second timeout, response capped at 300
  characters; any error uses the template. The text is cached on the suggestion row.
- Config: `AI_BASE_URL` (default `https://ai.sumopod.com/v1`), `SUMOPOD_API_KEY`, `AI_MODEL` (default `gpt-4o-mini`).
