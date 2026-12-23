---
name: checking-money-rules
description: Use when changing or reviewing anything in SakuPlan that produces or shows a rupiah figure, such as balances, safe-to-spend, bills, goals, budgets, reports, suggestions, notifications or their labels, and when a money test passes but the figure looks wrong.
---

# Checking money rules

A figure is correct when a hand calculation from `docs/FINANCIAL_RULES.md` gives the same number on a real database.
Reading the code, or a passing test whose expected value came from the code, shows nothing.

## Steps

1. Find the rule in `docs/FINANCIAL_RULES.md`. If it is not there, stop and ask the product owner with a worked
   example of each option, then record the decision in that file.
2. Work out the expected figure by hand. Write the sum in the test next to the number.
3. Add the case to `api/tests/integration/money_rules_test.go`. Its `moneyWorld` helper sets up a user, account, bills,
   goals and budget on PostgreSQL through the real services.
4. Run it before changing code. For a bug, it must fail with the wrong figure you predicted.
5. Fix, then run every money test, not only the new one:
   `cd api && go test -tags=integration -count=1 -run 'Money|Postgres' ./tests/integration/`
6. Follow the figure to every place it is shown: dashboard, safe-to-spend detail, budget, report, notification,
   suggestion, export, and the mobile label. They must agree, and the label must name everything the figure contains.

## Situations to try

Each of these was a real bug or is next to one. Try every row that touches the change.

| Situation | What went wrong |
|---|---|
| Due today, checked after midnight | Midnight due time was "before now", so the bill was not reserved |
| Overdue, one month and several | Only future due dates were counted |
| Action, then reversal | Bill stayed paid and goal progress stayed up although the money was back |
| Reversal, then the same action again | Blocked by a unique constraint |
| Commitment set in both a goal and a budget | Saving money lowered safe-to-spend twice |
| 00:00 to 07:00 in Jakarta on the 1st | Still the previous month in UTC |
| Payday or due day 29, 30, 31 | January 31 plus one month skipped February |
| Exactly at the limit, one rupiah over | Off by one in comparisons |
| Balance or result below zero | Must stay negative and visible |
| Same request sent twice, and at the same time | Must not move money twice |

Test doubles in `internal/testkit` can return fixed totals. They cannot prove a SQL rule; use the integration test.

## Report

For each figure: the situation, the hand calculation, the figure from the program, the test name, and the command output
with its exit code. Say which rows of the table you did not try.
