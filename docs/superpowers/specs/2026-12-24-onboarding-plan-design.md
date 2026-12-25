# Onboarding: a first plan from the user's own facts

Replaces the onboarding parts of `2026-08-09-dc-prototype-phase3.md` (Tasks 11 to 15) and design_handoff Phase E.
Evidence: `docs/research/reports/Rencana keuangan per persona Indonesia.md`.

## Goal

A new user answers seven short questions and gets a plan for one payday cycle, can change every line, and activates
it. The plan fits singles, couples, parents, single parents, people supporting their parents and people with varying
income because it is built from their amounts, not from a persona or percentages.

**Not in scope:** asking marital status, religion, children's names, ages or schools; default shares per persona; AI
figures; advice on financial products; repeating onboarding after it is completed.

## Approaches considered

- **Rules in the API (chosen):** consistent, testable, explains every line.
- Templates per persona: quicker, but no Indonesian data supports the shares.
- AI writes the plan: ruled out, AI may not be the source of figures.

## Requirements

| ID | Requirement |
|---|---|
| ONB-001 | After registration the user goes to onboarding, may skip it, and may start it later from Profil until completed. |
| ONB-002 | Seven questions, each with a reason and "belum yakin" or skip. Answers stay in memory only until the plan is saved. |
| ONB-003 | The API calculates a preview without storing anything. |
| ONB-004 | Applying stores accounts, bills, goals, payday and budgets in one transaction, idempotently. |
| ONB-005 | A deficit is shown as such, with help contacts and without saving or borrowing suggestions. |
| ONB-006 | Every line says "dari jawabanmu" or "perkiraan" and can be changed. The formula can be opened, with the text that this is a simulation and not financial advice. |

## Questions

1. Tujuan utama: cukup sampai gajian, dana darurat, menabung untuk sesuatu, melunasi utang. A saving goal asks name,
   target amount and date; for an emergency fund one month of bills and living costs is suggested, marked "perkiraan".
2. Siapa yang dibiayai, then a checklist of costs that exist (popok/susu, pengasuh, SPP, uang saku, les, sewa,
   kiriman orang tua). It only decides which rows question 6 shows. The household itself is not stored.
3. Tanggal gajian yang biasa, and kapan uang masuk berikutnya (it sets only the first cycle); tetap atau tidak tetap.
   On payday itself: sudah masuk atau belum. No payday known: calendar month, payday 1.
4. Jumlah per siklus. Tidak tetap: the lowest month, after work costs. "Jangan masukkan uang yang belum pasti,
   misalnya nafkah atau THR."
5. Uang yang ada sekarang, per account, and whether it is for daily spending. At least one account is needed before
   bills can be saved; the user confirms a balance of 0.
6. One list. A cost with a due day is a bill (rent, instalments, school fees, transfers to parents): amount, day,
   "sudah dibayar?", "ada yang terlambat?", kept as its first unpaid due date. The rest is living costs per month.
   Instalments: the user is told to stop the bill after the last one.
7. Yang berbeda bulan ini and biaya besar yang akan datang: amount still missing and date.

Accounts, bills, goals and the profile buffer that exist already are shown filled in, by id, with ledger balances.

## Calculation

Integers only. A cycle runs from a payday to the day before the next.

**Full cycle**, from the next payday. When today is payday it starts today.

    bills    = unpaid occurrences due in the cycle; a monthly bill counts at least once in every full cycle
    living   = the typed monthly living costs
    needs    = income - bills - living - (shortfall of the first part)
    needs < 0:  "Kurang untuk kebutuhan: -needs"; reserve, dated and savings are 0
    reserve  = min(needs, max(income * 5 / 100, profile buffer))
    existing = commitments of goals the user has already
    dated    = per large cost due on or after the cycle's start: ceil(amount / paydays from its start through the date)
    most     = needs - reserve - existing - dated

Refined after the money review of 2026-12-25:

- A large cost due within the cycle cannot wait. It is subtracted with the bills, before `needs`.
- Money of the coming payday that is in already (at most 7 days early): there is no first part. The full cycle runs from
  today to the day before the payday after that, and living costs of the days before the payday come on top of the month.
  Beranda counts the same way (Early salary in `docs/FINANCIAL_RULES.md`).
- Money still to come early does not move the cycle. Money that comes late, at most 7 days, starts the cycle that day.
  A monthly bill counts at least once from the payday on, so one paid before late money comes is not counted twice.
- The first part also holds the profile buffer and what existing goals still ask for in the present cycle.
- The reserve cannot go below the profile buffer, because safe-to-spend holds that anyway.
- "Belum yakin" for bills leaves the plan incomplete, also when some bills are known (`bills_unsure`).
- Savings need a goal. A budget alone would hold them only until it ends.
- One month, the suggested emergency fund, counts every bill once, without what is overdue.

- `most < 0`: "Belum bisa menyisihkan ..." per large cost, latest due date first, whose commitment becomes 0. This is
  kept apart from a shortfall in needs.
- `most >= 0`: "Paling banyak <most> bisa ditabung". Savings start at 0 and the user chooses up to `most`. What is not
  chosen is shown as "Belum dialokasikan". Changing a line changes `most` first.
- Income, bills or living costs unanswered: no `most` at all, but "Belum lengkap: belanja pokok belum diisi". Never
  call the rest available.

**On payday** `available = money now + salary if it is not in yet` and `income = min(salary, available)`. What is above
that is "uang yang sudah ada": it covers a shortfall first and never raises a commitment that repeats.

**First part**, from today to the day before the next payday (none on payday), paid only from money in hand:

    income   = money in spendable accounts
    bills    = unpaid occurrences due before payday, overdue ones included
    living   = per line: ceil(monthly amount * days in the part / days in its cycle)
    dated    = large costs due before payday, in full
    rest     = income - bills - living - dated
    rest < 0:  shortfall, carried into the full cycle as "Kekurangan sebelum gajian"
    rest >= 0: reserve = min(rest, income * 5 / 100); savings 0

People with daily or weekly income see: "Belum termasuk uang yang akan masuk."

**Instalments:** only when income and instalments are above zero. `instalments * 100 > income * 30` warns,
`>= income * 40` warns strongly. The limits bind lenders, not users, and the text says so.

**Deficit order shown to the user** (our own assumption, labelled): food, housing, power and water, travel to work,
health, school; then instalments secured by a home or work vehicle; then minimum payments. The user decides about
transfers to parents; the app never lowers them by itself.

**Next to safe-to-spend.** The result explains why Beranda can differ: it still contains the living costs, and it also
holds the bills due on the next payday itself. Both amounts are named.

### Worked example

Payday 25, today 24 December, salary 8,000,000, 400,000 in cash. Bills: rent and utilities 2,000,000, motorcycle
900,000, parents 500,000, none due today. Living: food and transport 2,400,000, children 1,000,000. School entry
3,000,000 due 1 July. The user chooses to save 300,000.

    first part: 1 of 30 days, living = 80,000 + 33,334 = 113,334; rest = 286,666; reserve = 20,000
    needs    = 8,000,000 - 3,400,000 - 3,400,000 = 1,200,000
    reserve  = min(1,200,000, 400,000) = 400,000
    dated    = 3,000,000 / 7 paydays (25 Dec .. 25 Jun) -> 428,572
    most     = 1,200,000 - 400,000 - 428,572 = 371,428
    chosen   = 300,000, unallocated 71,428
    instalments 900,000 / 8,000,000 = 11.25%: no warning

Four people on 2,602,441 with bills 1,150,000, living 2,300,000 and the same school cost: needs = -847,559. Shown as
"Kurang untuk kebutuhan: Rp847.559" and apart from it "Belum bisa menyisihkan Rp428.572 untuk sekolah".

### Stored as

| Plan | Record |
|---|---|
| first part, full cycle | two budgets, both active, without overlap |
| living costs | allocations; bills are never allocations |
| dated + chosen savings + existing commitments | the budget's `savings_commitment` |
| each large cost, the saving goal | a goal with its own commitment and `commitment_starts_on` = start of the full cycle, or today for a cost due before it |
| reserve | the budget's `minimum_buffer`, which the user can release |
| bill answers | a bill with its first unpaid due date |

## Storage

- `users.onboarding_status`: pending, skipped, incomplete (stored without a budget, can be completed), completed, with a timestamp. Existing users become `skipped`.
- New default expense categories: Anak, Keluarga, Cicilan. In recommendations all three have weight 0.
- Answers themselves are not stored, nor logged, nor sent to the AI provider.

## API

- `POST /v1/onboarding/preview`: answers in, both parts with lines, source per line, warnings and formula out.
- `POST /v1/onboarding/apply` with `Idempotency-Key`: the same answers plus changed lines. Recalculates, validates like
  budget activation, needs `acknowledge_shortfall` on a deficit. Completed already: 409. The preview's date is
  sent along; on another day: 409 and a new preview. An active budget that overlaps is named in the preview and only
  closed after confirmation.
- `POST /v1/onboarding/skip`.
- Accounts, bills and goals entered before are included in the calculation and not created again.

## Budgets by payday cycle

The budget wizard proposes the current payday cycle instead of the calendar month. Existing budgets keep their dates.
When the last budget ends, Beranda offers the next cycle: living costs, reserve and savings are copied,
bills and dated costs are calculated again. It is only created after confirmation.

## Before public release

Impact assessment and legal review (PP 33/2026, in force on 16 January 2027; POJK 6/2026), separate consent for
financial data, and a fresh check of the OJK contact details.

## Tests

Hand-calculated cases for: single, couple, baby and school child, single parent, supporting parents, varying income,
needs above income (2,602,441 for four people), payday 31, onboarding on payday, large cost before payday, no payday
known, everything skipped. Properties: the parts of each period sum to its income; reserve and savings are 0 in a
deficit; a skipped answer never makes more money available; no cost is charged in both parts; applying twice changes nothing; a failure half-way stores nothing; preview and applied budget are equal.
