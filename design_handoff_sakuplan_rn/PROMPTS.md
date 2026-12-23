# PROMPTS.md — how to drive Claude Code through this handoff

Copy these messages verbatim. The structure matters more than the wording: one screen per message,
named doc sections instead of "follow the design", and the check script pasted back every time.

---

## 1. Kickoff — send this first, before any code

> Read `design_handoff_sakuplan_rn/CLAUDE.md`, `ROUTES.md`, `COMPONENT_CONTRACT.md`,
> `LAYOUT_TREES.md` and `STATES.md` in full before writing any code. Then reply with: (1) the list
> of files you will create, and (2) any place the docs conflict or are ambiguous. Write no code in
> this reply.

This turn forces the docs into context and surfaces misreadings before they become files. If the
file list does not match ROUTES.md, correct it here — not after five screens exist.

---

## 2. Per screen — one screen per message, never a batch

> Implement `app/bills.tsx` only. Sources: LAYOUT_TREES.md § 7, SCREENS.md § 7, STATES.md §
> "Tagihan berulang". Rules: import everything from COMPONENT_CONTRACT.md — declare no styled
> components, no fontSize, no hex; all four status branches in the documented order; copy verbatim.
> When done, run `node scripts/check-design.mjs`, paste the output, and list which STATES.md rows
> you forced and what you saw. Do not touch any other file.

Swap the path and section numbers per screen. The four load-bearing parts:

| Part | Why it is there |
| --- | --- |
| One screen per message | Batches are where it starts improvising. |
| Named doc sections | "Follow the design" resolves to whatever it already believes. |
| Paste the check output | Stops it self-certifying without running anything. |
| "Do not touch any other file" | Stops it refactoring your primitives mid-screen. |

### Suggested order

Beranda and safe-to-spend are written — use them as the reference. Then:

1. `app/(tabs)/lainnya.tsx` — § 5. Simplest; establishes the list-row pattern.
2. `app/accounts.tsx` — § 6.
3. `app/bills.tsx` — § 7. First real conditional work.
4. `app/goals.tsx` — § 8.
5. `app/notifications.tsx` — § 10.
6. `app/(tabs)/anggaran.tsx` — § 3. Inline editing.
7. `app/(tabs)/transaksi.tsx` — § 2. Form + history.
8. `app/(tabs)/laporan.tsx` — § 4. SVG chart.
9. `app/ai-review.tsx` — § 11.
10. `app/privacy.tsx` — § 12. Two-step danger zone.
11. `app/profile.tsx` — § 13. Toggle that changes two other screens.
12. `app/(onboarding)/index.tsx` — § Onboarding. One file, 4 steps.
13. `app/(auth)/index.tsx` — § Auth. One file, 2 modes.

---

## 3. When it drifts — quote the doc, do not explain the design

> `app/bills.tsx` line 34 declares `styled(Text)`. COMPONENT_CONTRACT.md § Typography says use
> `Body`. Fix and re-run the check script.

Correcting with a doc citation makes the doc the authority. Re-describing the design in chat teaches
it that chat is the authority — after which it will ask you instead of reading.

More of the same shape:

> Node order in `app/goals.tsx` does not match LAYOUT_TREES.md § 8: the progress bar must come after
> the name row, not before. Fix only that.

> STATES.md § Anggaran lists an over-budget row. `app/(tabs)/anggaran.tsx` renders only the
> under-budget branch. Add it and show me the forced state.

> That copy is not what SCREENS.md § 7 specifies. Use the string verbatim.

---

## 4. If it proposes a screen not in ROUTES.md

Reply with exactly this, and nothing else:

> Not in ROUTES.md. Ask before adding.

No discussion, no rationale. Any explanation is an invitation to negotiate the manifest.

---

## 5. Before it claims to be finished

> Run `find app -name '*.tsx' | wc -l` and `node scripts/check-design.mjs`. Paste both outputs. The
> count must be 18.

---

## Anti-patterns in your own prompting

| Do not send | Send instead |
| --- | --- |
| "Follow the design exactly" | "LAYOUT_TREES.md § 7, node order as listed" |
| "Build the remaining screens" | one screen, one message |
| "Make it look like the mockup" | "SCREENS.md § 7, copy verbatim" |
| "That's wrong, it should be green" | "DESIGN_TOKENS.md: `$terjaga`" |
| A screenshot of the drift | the doc section it violates |
| "Also while you're there, fix…" | a separate message after the check passes |
