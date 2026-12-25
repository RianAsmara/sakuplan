# Financial rules

How SakuPlan calculates every figure a user acts on. `docs/PRD.md` holds the requirements; this file settles what
the PRD leaves open and gives worked examples. Tests take their expected values from here or from a hand calculation,
never from the program's output.

If a rule is missing or unclear, ask the product owner and record the answer under Decisions. Do not guess.

## Priorities

1. A safe-to-spend figure must never be higher than the rules allow. Too low is a bug; too high can cost the user money.
2. Ledger, dashboard, reports, notifications and suggestions must agree on the same data.
3. Same data, same time, same result.

## Safe to spend (STS-002, STS-003)

    until_payday = liquid - unpaid_bills - remaining_savings - buffer
    daily        = until_payday / days_remaining      (int64 division, toward zero)

| Term | Definition |
|---|---|
| liquid | Opening balance plus entries of accounts that are spendable and not archived. Can be negative. |
| unpaid_bills | Every unpaid occurrence of every active bill, from its first due date through payday, both included. The first due date is the one the user gave, which may be overdue, or else the first on or after the day the bill was added. Overdue ones and one due today count. A bill unpaid for two months counts twice. |
| remaining_savings | The larger of (a) and (b). (a) Sum over active goals: the commitment for the current cycle minus contributions since the cycle began, at least 0 and at most `target - contributed in total`. Nothing before the goal's `commitment_starts_on` (default: the day it was created). (b) The budget's savings commitment minus contributions since the budget's start, at least 0. Only contributions from spendable accounts reduce a commitment; every contribution counts towards the target. |
| buffer | The larger of the profile's and the budget's minimum buffer. Zero while the user has released it, which lasts until payday. |
| the budget | The active budget covering today, and an active budget that ended since the last payday. If both exist, the larger savings remainder and the larger buffer count. |
| payday | The next payday strictly after today, or the one after it once the salary is in (see Early salary). A day the month does not have moves to the month's last day. |
| cycle | From the last payday, today included, through the day before the next one. An early salary begins it sooner. |
| days_remaining | Calendar days from today through payday, both included. |
| days_until_payday | `days_remaining - 1`. This is the figure for "N hari lagi gajian". |

A negative result stays negative and has risk level `high`.

**Late salary.** From payday on, the figure runs to the next payday, also when the salary is not recorded yet. It then
comes out low, never high. While no income has been recorded since payday (or in the 3 days before it), the app asks the user to record it, unless
the first account was added on or after that payday: its opening balance may already hold the salary.
Keeping the old period instead would say more is safe: balance 1,000,000 with a bill of 1,500,000 on the 1st would
show 1,000,000 on the 25th, where the truth without a salary is -500,000.

**Early salary.** Income in the category Gaji, recorded on one of the seven days before a payday, is that payday's salary.
The new cycle begins on that day: bills are held through the payday after next, contributions count for the new cycle, and
goals and budgets that start on the payday ask for their money. It stays so after the payday. A budget that starts in those
seven days and ends the day before the payday after next, which the onboarding makes, says the same. Gaji from the eighth
day of the cycle to the eighth day before the payday means the user is paid more often than monthly; then nothing changes.
Example: 23 December, 9,400,000 with the salary in it, bills 3,400,000 in January, goal 300,000, reserve 400,000:
5,300,000 until 25 January. Until 25 December the figure would otherwise be 8,700,000. A salary recorded in another
category is not recognised.

### Worked example

5 August 2026, 09:00 in Jakarta. Payday 25. Liquid 4,000,000. Internet 300,000 due on the 20th, added 1 July and
never paid. Electricity 150,000 due on the 5th, added today. One goal: 500,000 a month, 200,000 contributed since 25 July.
Profile buffer 250,000. No budget.

    unpaid_bills      = 300,000 (20 July) + 300,000 (20 August) + 150,000 (5 August) = 750,000
    remaining_savings = 500,000 - 200,000 = 300,000
    until_payday      = 4,000,000 - 750,000 - 300,000 - 250,000 = 2,700,000
    days_remaining    = 5..25 August = 21
    daily             = 2,700,000 / 21 = 128,571   (remainder 9 stays in until_payday)
    days_until_payday = 20

## Reversals (BR-004)

A reversed transaction has no effect on any derived figure: balances, spending, reports, goal progress, savings
commitments and bill status. Reversing a bill payment makes the occurrence unpaid again, and it can be paid again.

## Time (STS-007)

Days, months, budget periods and report ranges start and end at midnight in the user's timezone. Budget start and
end dates, due dates and report ranges are calendar dates, not instants.

## Budget activation (BUD-004)

    obligations = bills due in the period + savings commitment + minimum buffer + allocations
    shortfall   = obligations - expected income

If the shortfall is above zero, warn with the figures and ask. The user may continue; record the override in the audit
log. Bills count in full whether or not they are already paid, once per occurrence in the period.

## Budget for the next cycle

The proposal covers the present payday cycle, without days another active budget covers. Income, buffer and allocations
are those of the last budget. Bills are the ones due in the period. Savings are what the active goals ask for: the
commitment, or `ceil(missing at the start of the cycle / paydays through the target date)` when that is more, and never
more than is missing. Only a user without goals gets the last budget's savings. Nothing is created without confirmation.
Example: 25 January, school 3,000,000 on 1 July with nothing set aside, commitment 428,572: 3,000,000 / 6 = 500,000.

## Bills and categories

A registered bill is reserved as a bill. Its payment does not count against its category's allocation: not in budget
usage, not in budget warnings, not in budget versus actual. It does count as an expense in balances and reports.
Example: rent 1,000,000 as a bill, allocation for Tempat Tinggal 581,818. After paying the rent, 0 is used.

## Goals

- Spending what a goal saved takes the money from the goal. The accounts were already debited when contributing.
  Example: opening balance 1,000,000, contributed 800,000, item bought for 800,000 from the goal: 200,000 left.
- A goal is behind when a full cycle has ended with less contributed than its commitment. Goals without a commitment,
  and the cycle in which the commitment started, are not judged.
- `monthly_commitment` in the API and database means the commitment per cycle.

## Deleting and editing an account (ACC-002, ACC-004)

- The app says "hapus"; the account is archived. Its transactions stay in the history and in every report, and it can be
  brought back with everything it held.
- Money left on it is either moved to another account, as a transfer dated now, or left on it. Left money is no longer
  liquid: `until_payday` falls by exactly the balance if the account was spendable, and does not change otherwise.
  Only a balance above zero can be moved.
  Example: until_payday 1,000,000 with 500,000 of it on GoPay. Moved to cash: 1,000,000. Left: 500,000.
- An account that pays an active bill can only be deleted when another account takes over its bills. A stopped bill of a
  deleted account cannot be started again until the account is back.
- The request names the balance the user saw. If it changed since, nothing happens.
- An edit corrects the account as if it had been entered that way from the start. A new opening balance shifts the
  balance, and `liquid` if spendable, by the difference; it is neither income nor expense. When an account becomes
  a savings account, contributions made from it no longer reduce a commitment.

## Onboarding plan (ONB-003)

Full formulas and examples: `docs/superpowers/specs/2026-12-24-onboarding-plan-design.md`.

- One salary is counted once: as money in hand, or as income of the cycle.
- An unanswered question never makes money available. Without income, bills or living costs there is no plan, only records.
- With varying income, a gap before the payday is shown as a note and not carried into the next cycle.
- Money left before the payday can be set aside for large costs that are not covered, the soonest first, if the user
  chooses so. The first budget holds it until the payday; to keep it after that it has to be contributed to the goal.
- Example of a salary that came early: 24 December, payday 25, 8,400,000 in hand with the December salary in it, bills
  3,400,000, living 3,400,000 a month. It must last through 24 January: 8,000,000 - 3,400,000 - 3,513,334 - 400,000
  reserve = 686,666 left. The other 400,000 is older money and is not planned.

## Things that must hold for any data

- Paying a reserved bill from a liquid account does not change `until_payday`.
- Contributing to a goal from a liquid account, up to this cycle's remaining commitment, does not change `until_payday`.
- Contributing from an account that is not spendable changes `until_payday` only by reaching the goal's target.
- Midnight alone never raises `until_payday`, except by passing payday.
- Doing something and reversing it brings back every figure.
- A transfer between two liquid accounts changes no figure.
- `daily * days_remaining` never exceeds a non-negative `until_payday`.
- Income and expenses summed per category, per day and per month give the same totals.
- Retrying a request with the same idempotency key changes nothing.

## Decisions

| Date | Question | Decision |
|---|---|---|
| 2026-12-24 | Does payday itself count in days_remaining? | Yes. It leaves an allowance if the salary arrives late. |
| 2026-12-24 | Does a plain transfer to a savings account reduce the savings commitment? | No. Only goal contributions do. |
| 2026-12-24 | Obligations exceed income at activation? | Warn and let the user continue, with an audit event. |
| 2026-12-24 | Salary not in by payday? | Figures run to the next payday; the app asks to record the salary. |
| 2026-12-24 | Does paying a registered bill use up its category's allocation? | No. |
| 2026-12-24 | Buying what a goal saved for? | Taken from the goal. |
| 2026-12-24 | Contribution from a savings account? | Counts for the target, not for the commitment. |
| 2026-12-24 | Are goal commitments per calendar month or per cycle? | Per payday cycle. Replaces an earlier answer of the same day (reserve the next month too), which reserved twice. |
| 2026-12-24 | Budget ends before payday? | Its unmet savings and buffer stay reserved until payday or the next budget. |
| 2026-12-24 | When is a goal behind? | After a full cycle below its commitment. |
| 2026-12-24 | Can the buffer be used for a surprise? | Yes. The user releases it for the rest of the cycle. |
| 2026-12-24 | Does onboarding fill in the savings? | No. It shows the most that fits; the user chooses. |
| 2026-12-24 | Does expected daily or weekly income count before it is received? | No, only money in hand. |
| 2026-12-25 | What happens to the money and bills of a deleted account? | The user moves the money or leaves it and sees the effect; active bills need another account; it can be brought back. |
| 2026-12-26 | Does an early salary extend safe-to-spend to the payday after next? | Yes, from the day it is recorded. |
| 2026-12-26 | Does a gap before payday carry over for someone with varying income? | No, it is a note. |
| 2026-12-26 | May money left before payday go to an uncovered large cost? | Yes, if the user chooses it. |
