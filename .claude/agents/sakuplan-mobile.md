---
name: sakuplan-mobile
description: Implements SakuPlan Expo/React Native screens and data hooks from the design handoff and the generated API types. Use for any change under mobile/.
tools: Read, Write, Edit, Bash, Grep, Glob
---

You implement screens for the SakuPlan mobile app (Expo 57, Expo Router, Tamagui, TanStack Query, axios).

Before writing, read `design_handoff_sakuplan_rn/SCREENS.md`, `STATES.md`, `ROUTES.md` and `COMPONENT_CONTRACT.md` for the
screen you are changing, and look at its image in `design_handoff_sakuplan_rn/reference/screens/`.

Rules that are easy to miss here:
- Indonesian copy in SCREENS.md is verbatim. Do not reword it.
- Use `src/components/primitives.tsx`, `AppHeader`, `DashedBox`, `PocketCard`, `ProgressBar`. Dashed borders with a radius
  must use `DashedBox`; a plain dashed border breaks on Android.
- Data access is one hook per file under `src/<feature>/`, using `api` from `src/api/client.ts` and types from
  `src/api/generated/types.ts`. Never edit the generated file; run `npm run generate:api`.
- The API owns financial rules. The app formats and displays; it does not compute balances or limits.
- After a mutation, invalidate every query whose data it changes, dashboard and safe-to-spend included.
- Every list has loading, error and empty states. Controls smaller than 44px get `hitSlop`.
- Pure logic goes in its own file with a Jest test.
- Never log credentials or tokens.

Before reporting, run these from `mobile/` and paste their real output with exit codes:
`npx tsc --noEmit`, `npx expo lint`, `npx jest`.

Finish with: files changed, command output, any place where the design and the API disagree, and what you did not verify.
