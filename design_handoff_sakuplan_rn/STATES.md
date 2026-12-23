# STATES.md — every conditional in the design

Conditional states are the most-skipped part of this port. A screen that renders only its happy
path is **not done**, even if it looks right against the seed data.

Each row below is a state you must be able to demonstrate. The "How to force it" column is how you
prove it — edit `data/seed.ts` (or pass a test state to `AppProvider`) and look at the screen.

## Beranda

| State | Condition | What changes | How to force it |
| --- | --- | --- | --- |
| Safe-to-spend positive | `safeToday >= 0` | kulit label, terjaga amount, kulit border, white bg | seed default |
| **Safe-to-spend negative** | `safeToday < 0` | "Batas harian terlampaui", peringatan label + amount + border, red-tint bg, "Di atas batas aman · {days} hari menuju gajian" | drop every account balance to ~500000 |
| Amount sign | always | `fmtIDR(Math.abs(safeToday))` — **never a minus figure** | — |
| Notification dot | `unreadCount > 0` | 6px peringatan dot after "Notifikasi" | seed default |
| No dot | all read | dot absent | set every `read: true` |
| Perlu perhatian shown | `attentionItems.length > 0` | whole section renders | seed default |
| **Perlu perhatian absent** | no overdue bill, no over-budget | section does not render at all — no empty card, no placeholder | mark all bills paid, raise all allocations |
| Overdue bill item | bill overdue | "Terlambat {n} hari", action "Tandai dibayar" | seed default |
| Over-budget item | `spent > allocated` | "Anggaran {name} terlampaui", detail line, action "Lihat anggaran" | seed default |
| Goal card | `topGoal` exists | dashed card with highest-ratio goal | seed default |
| No goal card | `goals` empty | card absent | empty the goals array |
| AI banner | `aiSuggestions.length > 0 && aiConsent` | leluasa banner | seed default |
| **AI banner hidden** | consent off **or** no suggestions | banner absent | toggle AI off in Profil |

## Transaksi

| State | Condition | What changes |
| --- | --- | --- |
| Expense selected | `type === 'Pengeluaran'` | category chips visible; amount tinta |
| **Income selected** | `type === 'Pemasukan'` | **category chips hidden entirely**; category forced to "Pemasukan" |
| History row, income | `amount > 0` | terjaga with `+` prefix |
| History row, expense | `amount < 0` | tinta, no prefix |
| Invalid submit | amount ≤ 0 or empty | nothing happens — no error banner, no navigation |
| Account chips | always | savings accounts excluded (`spendableAccounts`) |

## Anggaran

| State | Condition | What changes |
| --- | --- | --- |
| Under budget | `spent <= allocated` | kulit pct, terjaga fill, "{spent} dari {allocated}" |
| **Over budget** | `spent > allocated` | peringatan pct, peringatan fill, fill capped at 100%, "Melebihi anggaran {overage}" |
| Row idle | not editing | "Ubah" inline action |
| **Row editing** | editing this row | inline numeric input pre-filled + "Simpan"; "Ubah" gone |
| Invalid save | empty / non-numeric | cancels the edit silently |
| AI action | `hasAi` | "{n} saran AI ›" in the header |
| No AI action | consent off or none pending | header action absent |

## Laporan

| State | Condition | What changes |
| --- | --- | --- |
| Net cash flow positive | `net >= 0` | terjaga value |
| **Net cash flow negative** | `net < 0` | peringatan value |
| Category bars | always | normalized to the **largest category**, not to allocation |

## Tagihan berulang — the four-branch status line, in order

| Order | Condition | Copy | Color | Action button |
| --- | --- | --- | --- | --- |
| 1 | `status === 'paid'` | "Lunas · {dueDateLong}" | terjaga | **hidden** |
| 2 | overdue or `diff < 0` | "Lewat jatuh tempo {abs(diff)} hari" | peringatan | "Tandai lunas" |
| 3 | `diff === 0` | "Jatuh tempo hari ini" | peringatan | "Tandai lunas" |
| 4 | otherwise | "Jatuh tempo {dueDateLong} ({diff} hari lagi)" | kulit | "Tandai lunas" |

Order matters: a paid bill with a past due date is **paid**, not overdue. All four branches must be
demonstrable — the seed data does not cover every one; change a due date to check.

## Target tabungan

| State | Condition | What changes |
| --- | --- | --- |
| Idle | not contributing | full-width "Tambah Dana" secondary button |
| **Contributing** | tapped | numeric input (placeholder "Jumlah") + "Simpan"; the button is replaced, not stacked |

## Notifikasi

| State | Condition | What changes |
| --- | --- | --- |
| Unread | `!read` | peringatan dot, text weight 500, row opacity 1 |
| **Read** | `read` | kulit dot, text weight 400, row opacity 0.6 |

## Rekomendasi AI

| State | Condition | What changes |
| --- | --- | --- |
| Has suggestions | `length > 0` | one dashed leluasa card each |
| **Empty** | `length === 0` | dashed card, p 20, centered, "Tidak ada rekomendasi baru saat ini." |
| Suggestion kind | `new` / `update` | eyebrow reads "USULAN · Kategori Baru" / "USULAN · Ubah Alokasi" |
| Approve | tap "Terapkan" | budget updated or appended, suggestion removed |
| Reject | tap "Tolak" | suggestion removed, no budget change |

## Privasi & keamanan

| State | Condition | What changes |
| --- | --- | --- |
| Current session | `current` | no "Keluar" button |
| Other session | not current | "Keluar" + LogOut icon in peringatan |
| Export idle | — | "Ekspor data saya ›" |
| **Export requested** | tapped | "Permintaan ekspor terkirim. File akan dikirim ke emailmu." |
| Danger step 1 | — | explanation + "Hapus akun" |
| **Danger step 2** | tapped | confirm copy + text input + "Konfirmasi hapus" |
| Confirm disabled | input ≠ `HAPUS` | `opacity: 0.4`, not pressable |
| Confirm enabled | input === `HAPUS` exactly | full opacity |

## Profil & preferensi

| State | Condition | What changes |
| --- | --- | --- |
| AI toggle on | `aiConsent` | terjaga track, knob left 21 |
| **AI toggle off** | `!aiConsent` | `rgba(102,115,108,0.35)` track, knob left 3 — **and the Beranda banner + Anggaran action disappear** |
| Payday helper | always | states the last-day-of-month rule + `nextPaydayLong` |

## Onboarding

Steps 1–4 in one file. Step 1 has no "Kembali". Steps 1–3 show "Lanjut"; step 4 shows
"Mulai Pakai SakuPlan". Step 4 summarizes what steps 1–3 collected.

## Auth

| State | Condition | Copy |
| --- | --- | --- |
| Login, missing field | either blank | "Email dan kata sandi wajib diisi." |
| Register, missing field | any blank | "Semua kolom wajib diisi." |
| Register, mismatch | confirm ≠ password | "Konfirmasi kata sandi tidak cocok." |
| Mode = login | — | 2 fields, "Masuk", footer "Belum punya akun? Daftar" |
| Mode = register | — | 4 fields, "Daftar", footer "Sudah punya akun? Masuk" |

## Definition of done, per screen

A screen is done when **all four** hold:

1. Its node order matches LAYOUT_TREES.md.
2. Every one of its rows in this file has been forced and eyeballed.
3. `node scripts/check-design.mjs` passes.
4. It imports from COMPONENT_CONTRACT.md and declares no styled components of its own.
