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

1. Tujuan utama bulan ini: cukup sampai gajian, dana darurat, menabung untuk sesuatu, melunasi utang.
2. Siapa yang dibiayai, then a checklist of costs that exist (popok/susu, pengasuh, SPP, uang saku, les, sewa,
   kiriman orang tua). Only the checked costs are asked for. The household itself is not stored.
3. Kapan uang masuk berikutnya; tetap atau tidak tetap. On payday itself: sudah masuk atau belum.
4. Jumlah per siklus. Tidak tetap: the lowest month, after work costs.
5. Uang yang ada sekarang, per account, and whether it is for daily spending.
6. Tagihan dan cicilan with due day; belanja pokok (makan, transportasi, and checked daily costs) per month.
7. Yang berbeda bulan ini; biaya besar yang akan datang with amount and date.

## Calculation

Integers only. `cycle` = from one payday to the day before the next.

**Full cycle**, starting at the next payday (or today, when today is payday and the salary is not in yet):

    bills    = every occurrence due in the cycle: bills, instalments, fixed transfers such as to parents
    living   = the typed monthly living costs
    dated    = for each large cost: ceil(amount / paydays from the cycle's start through its date), at least 1 payday
    rest     = income - bills - living - dated
    rest < 0:  shortfall = -rest, reserve = 0, savings = 0
    rest >= 0: reserve = min(rest, income * 5 / 100), savings = rest - reserve

`savings` goes to the goal from question 1. For "cukup sampai gajian" and "melunasi utang" it stays unallocated.

**First part**, from today to the day before that payday, paid from the money that is there now:

    income   = money in spendable accounts
    bills    = unpaid occurrences due in it
    living   = typed monthly amount * days in the part / days in its cycle
    dated    = large costs due before payday, in full
    reserve and shortfall as above; what is left stays unallocated and savings are 0

Both become budgets. There is no first part when the full cycle starts today.

**Instalments:** `instalments * 100 > income * 30` warns, `>= income * 40` warns strongly. The limits bind lenders, not
users, and the text says so.

**Deficit order shown to the user** (our own assumption, labelled): food, housing, power and water, travel to work,
health, school; then instalments secured by a home or work vehicle; then minimum payments. The user decides about
transfers to parents; the app never lowers them by itself.

### Worked example

Payday 25, today 24 December, salary 8,000,000, 400,000 in cash. Bills: rent and utilities 2,000,000, motorcycle
900,000, parents 500,000. Living: food and transport 2,400,000, children 1,000,000. School entry 3,000,000 due 1 July.

    dated    = 3,000,000 / 7 paydays (25 Dec .. 25 Jun) -> 428,572 (rounded up)
    rest     = 8,000,000 - 3,400,000 - 3,400,000 - 428,572 = 771,428
    reserve  = min(771,428, 400,000) = 400,000
    savings  = 371,428
    first part, 24 December, 1 of 30 days: living = 113,333; rest = 286,667 without bills due; reserve = 20,000

    instalments 900,000 / 8,000,000 = 11.25%: no warning

## Storage

- `users.onboarding_status`: pending, skipped, completed, with a timestamp. Existing users become `skipped`.
- New default expense categories: Anak, Keluarga, Cicilan.
- Reserve is the budget's `minimum_buffer`. Large costs are goals with a target date and commitment.
- Answers themselves are not stored, nor logged, nor sent to the AI provider.

## API

- `POST /v1/onboarding/preview`: answers in, both parts with lines, source per line, warnings and formula out.
- `POST /v1/onboarding/apply` with `Idempotency-Key`: the same answers plus changed lines. Recalculates, validates like
  budget activation, needs `acknowledge_shortfall` on a deficit. Completed already: 409.
- `POST /v1/onboarding/skip`.
- Accounts, bills and goals entered before are included in the calculation and not created again.

## Budgets by payday cycle

The budget wizard proposes the current payday cycle instead of the calendar month. Existing budgets keep their dates.
When the last budget ends, Beranda offers the next cycle with the same figures; it is only created after confirmation.

## Before public release

Impact assessment and legal review (PP 33/2026, in force on 16 January 2027; POJK 6/2026), separate consent for
financial data, and a fresh check of the OJK contact details.

## Tests

Hand-calculated cases for: single, couple, baby and school child, single parent, supporting parents, varying income,
needs above income (2,602,441 for four people), payday 31, onboarding on payday, large cost before payday, no payday
known, everything skipped. Properties: the parts of each period sum to its income; reserve and savings are 0 in a
deficit; applying twice changes nothing; a failure half-way stores nothing; preview and applied budget are equal.
