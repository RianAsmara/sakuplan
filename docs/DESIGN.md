# Mobile design

The visual reference for `mobile/`. It replaces the earlier `design_handoff` look (paper ledger, dashed cards, three
typefaces). Tokens live in `mobile/tamagui.config.ts`, type roles and controls in `mobile/src/components/primitives.tsx`.

## Principles

1. The figure the user came for is the largest thing on the screen.
2. Every figure is named by what it is. Different things are never added up under one label.
3. Important actions are buttons at least 48 dp high, not small links.

## Type

Hanken Grotesk for everything. Its digits share one width, so amounts line up without a monospaced face.
Body text is 16, supporting text 14, and nothing is smaller than 13. No text in capitals; no small label above a heading.

## Colour

| Token | Use |
|---|---|
| `terjagaTua` #00574D | The panel on Beranda and the splash screen. Nothing else. |
| `terjaga` #006B5E | Primary buttons, links, selection, income |
| `terjagaMuda` | Secondary buttons, with `terjagaTua` text |
| `leluasa` | Savings, expenses in the report chart: fills only. Text uses `leluasaTeks`. |
| `peringatan` | Overdue, over budget, errors, destructive actions |
| `kulit` | Supporting text |

Text has a contrast of at least 4.5:1, input borders 3:1. Colour never carries meaning alone; a label says it too.

## Layout

White page, sections under an 18 bold heading, rows separated by one hairline. No cards around lists, no dashed
borders, no accent bar on one side of a box.

## States

- Loading: `SkeletonRows`. Failed: `ErrorState` with a retry. Empty: `EmptyState` with the next step.
- A figure that did not load is never shown as zero.
- A failed action explains itself next to its button (`ErrorBanner`). For money requests use `moneyErrorMessage`.
- Marking a bill paid can be undone on the spot.

## Splash screen

Logo and name in white on `terjagaTua`, so a signed-in user goes from the splash into the same green on Beranda. It
stays until the fonts and the session are ready, for at most 4 seconds; after that a spinner takes over.
`mobile/assets/splash-icon.png` is 192 dp wide, and Android 12 and later cut it to a circle of that width: keep the
artwork inside it. Changing it needs `npx expo prebuild -p android` and a new build.
