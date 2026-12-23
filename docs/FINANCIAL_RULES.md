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
| unpaid_bills | Every unpaid occurrence of every active bill, from the day the bill was added through payday, both included. Overdue ones and one due today count. A bill unpaid for two months counts twice. |
| remaining_savings | The larger of (a) and (b), never below zero. (a) Sum over active goals of `min(monthly_commitment - contributed this calendar month, target - contributed in total)`, each at least 0. (b) The active budget's savings commitment minus goal contributions inside the budget period. |
| buffer | The larger of the profile's and the active budget's minimum buffer. |
| payday | The next payday strictly after today. A day the month does not have moves to the month's last day. |
| days_remaining | Calendar days from today through payday, both included. |
| days_until_payday | `days_remaining - 1`. This is the figure for "N hari lagi gajian". |

A negative result stays negative and has risk level `high`.

### Worked example

5 August 2026, 09:00 in Jakarta. Payday 25. Liquid 4,000,000. Internet 300,000 due on the 20th, added 1 July and
never paid. Electricity 150,000 due on the 5th, added today. One goal: 500,000 a month, 200,000 contributed this month.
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

## Things that must hold for any data

- Paying a reserved bill from a liquid account does not change `until_payday`.
- Contributing to a goal from a liquid account, up to the remaining commitment, does not change `until_payday`.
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
