# COMPONENT_CONTRACT.md — what to import, what never to write

Everything in `code/components/`, `code/lib/` and `code/store/` is **finished**. Import it. Do not
reimplement it, do not adapt it inline, do not write a local copy because an import path was
awkward — fix the path.

Check this table before writing any JSX. If a row covers what you need, the row is the answer.

## Typography — `components/primitives`

| Need | Import | Never write |
| --- | --- | --- |
| Tab screen title | `TabTitle` | `<Text fontSize={24}>` |
| Detail header title | `DetailTitle` | any 18px `<Text>` |
| "Perlu perhatian", "Riwayat", "Identitas" … | `SectionHeading` | bold 14px Text |
| Group label in Lainnya | `GroupLabel` | uppercase Text with letterSpacing |
| Body copy 14 / 13 | `Body` / `BodyS` | `<Text>` |
| Muted 12 / 11 | `Meta` / `MetaS` | `<Text color="$kulit">` |
| 10px tracked eyebrow, chart labels | `Micro` | — |
| **Any currency figure** | `Amount` | `<Text fontFamily="$mono">` |
| Uppercase mono form label | `FieldLabel` | — |
| Wordmark, flow and auth headings | `Wordmark`, `DisplayHeading`, `AuthHeading` | Fraunces by hand |

`Amount` carries `tabular-nums`. A currency figure rendered with anything else is a defect even
when the string is right. Use the size variants already declared in `primitives.tsx` — if a spec
size has no variant, **add it to `primitives.tsx`**, never inline in a screen.

## Layout & controls — `components/primitives`

| Need | Import |
| --- | --- |
| Main-app screen body (20px gutters) | `Screen` |
| Onboarding / auth body (24px gutters) | `FlowScreen` |
| 1px rule | `Hairline` |
| List row with hairline top border | `LedgerRow` (`pv` = 9 / 12 / 13 / 14 per spec) |
| Solid input | spread `inputStyle` / `inputFocusStyle` |
| Full-width green button | `PrimaryButton` + `ButtonLabel` |
| Outlined button | `SecondaryButton` + `ButtonLabel` |
| "Ubah" / "Tandai lunas" / "Lihat anggaran" | `InlineAction` |
| Selection chip | `Chip` + `ChipLabel` (+ `hitSlop` on the pressable) |

## Composites

| Need | Import | Never write |
| --- | --- | --- |
| Dashed card border | `DashedBox` from `components/DashedBox` | `borderStyle: 'dashed'` with any radius |
| Dashed divider line | `DashedRule` from `components/DashedBox` | a dashed-border View |
| Progress bar | `ProgressBar` from `components/ProgressBar` | a View with a nested fill View |
| Detail screen header | `DetailHeader({ title, onBack })` from `components/AppHeader` | a custom XStack with an arrow |
| Tab screen header | `TabHeader({ title, description, action })` | `TabTitle` placed by hand |
| Bottom tab bar | `TabBar` from `components/TabBar` | `tabBarStyle` on the navigator |

`DetailHeader` bleeds to the screen edges, so it sits **outside** the `Screen` body. Copy the
placement from `app/safe-to-spend.tsx`.

## Logic — `lib/` and `store/`

| Need | Import | Never write |
| --- | --- | --- |
| Currency string | `fmtIDR` / `fmtIDRSigned` from `lib/format` | `toLocaleString`, `Intl.NumberFormat`, manual grouping |
| Dates | `fmtDate`, `fmtDateLong`, `parseIso`, `daysBetween` from `lib/format` | `toLocaleDateString`, `new Date(iso)` |
| Numeric input sanitising | `digitsOnly` from `lib/format` | an inline regex |
| Any derived financial number | a selector in `lib/finance` | arithmetic inside a component |
| State + actions | `useApp()` from `store/AppStore` | local `useState` mirroring store data |

Selectors that already exist — use them instead of recomputing:
`computeDerived`, `attentionItems`, `budgetRows`, `billRows`, `goalRows`, `categoryBars`,
`transactionRows`, `topCategories`, `topGoal`, `budgetTotals`, `totalBalance`, `unreadCount`,
`hasAi`, `spendableAccounts`, `nextPaydayDate`, `cashflowChart`.

Mutations: `addTransaction`, `markBillPaid`, `addGoalFunds`, `setBudgetAllocation`,
`approveSuggestion`, `rejectSuggestion`.

If a screen needs a number `lib/finance.ts` does not expose, **add a selector there** and import
it. Arithmetic in JSX is a contract violation even when the result is correct.

## The reuse test

Before writing a `styled(...)` call or a `<View style={{…}}>` inside a screen file, answer: *which
row of this table was I unable to use, and why?* If you cannot name one, you are duplicating
something that already exists.

Screen files contain **layout composition and conditionals only.** A screen that declares its own
styled components has drifted — move them into `primitives.tsx` or delete them.
