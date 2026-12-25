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
- Older figures stay on screen when a refresh fails, and `FigureNotices` says so. `AppScreen` includes it; Beranda, which
  has its own layout, adds it itself.
- A field the API did not send is "Belum diketahui", and what depends on it gets no total.
- A failed action explains itself next to its button (`ErrorBanner`).
- An unclear outcome (no answer, timeout, 5xx) is not a failure. `UnclearOutcome` replaces the form, so nothing can be
  changed. Money requests (`useMoneyRequest`) offer "Coba lagi", which repeats exactly the same request. Other forms only
  lead back to the list, because sending them again could save twice.
- Marking a bill paid can be undone on the spot.
- An action that frees reserved money (stop a bill, archive a goal, release the buffer) uses `ConfirmAction` and first
  says what happens to that money.
- Deleting an account (`DeleteAccount`) asks where its money and bills go, with no answer filled in, and says what the
  answer does to safe-to-spend.

## Wording of figures

- The daily figure is "Rata-rata aman per hari": an average until payday, not what is left of today.
- Risk levels state a fact and do not judge: "Masih ada sisa", "Hampir tidak ada sisa", "Kurang sampai gajian".
- Say next to a figure what it leaves out: no bills entered, salary not recorded, buffer released.
- Name the period when it is not the calendar month. Adjustments say "saldo bertambah" or "saldo berkurang" and have a sign.
- Budget suggestions are "usulan anggaran". Rules calculate them; AI at most words the explanation.
- Questions whose answer changes what is reserved have no answer filled in.

## Splash screen

An empty pocket on `terjagaTua`; a coin falls in, the pocket gives way a little, and the name comes in below it (0.9 s). Then it
fades into the app, which has the same green on Beranda.

- The system shows `mobile/assets/splash-icon.png` first: 192 dp wide, cut to a circle of that width on Android 12 and later.
- `mobile/modules/motion-splash` takes over with the same picture and plays the motion with Android's MotionLayout. The motion is
  in `res/xml/motion_splash_scene.xml`, its shapes come from `docs/design/logo/splash-parts.md`. When the shapes change, change
  both, or the picture jumps. With animations switched off in Android it goes to the last frame at once.
- It waits for the fonts and the session, for at most 4 seconds; after that a spinner takes over.
- Any change here needs a new APK.
