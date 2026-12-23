# ROUTES.md — the closed route manifest

**This list is complete. Do not create a screen that is not on it.** No settings screen, no
"add transaction" screen, no budget-detail screen, no splash, no separate profile-edit. If you
believe a screen is missing, **stop and ask** — do not add it.

Every file below is the only file allowed at that path.

## Tabs — `app/(tabs)/`

| File | Title | Spec |
| --- | --- | --- |
| `_layout.tsx` | — | SCREENS.md § Bottom tab bar — **written** |
| `index.tsx` | Beranda (no title header) | § 1 — **written, reference implementation** |
| `transaksi.tsx` | Transaksi | § 2 |
| `anggaran.tsx` | Anggaran | § 3 |
| `laporan.tsx` | Laporan | § 4 |
| `lainnya.tsx` | Lainnya | § 5 |

## Detail screens — `app/` (outside the tabs group; tab bar hidden)

| File | Title | Spec |
| --- | --- | --- |
| `safe-to-spend.tsx` | Rincian aman belanja | § 9 — **written, reference implementation** |
| `accounts.tsx` | Akun & saldo | § 6 |
| `bills.tsx` | Tagihan berulang | § 7 |
| `goals.tsx` | Target tabungan | § 8 |
| `notifications.tsx` | Notifikasi | § 10 |
| `ai-review.tsx` | Rekomendasi AI | § 11 |
| `privacy.tsx` | Privasi & keamanan | § 12 |
| `profile.tsx` | Profil & preferensi | § 13 |

Back navigation on all eight: natural stack pop. Do not hardcode a back target.

## Flows — outside the tab shell

| File | Spec |
| --- | --- |
| `app/(onboarding)/index.tsx` | § Onboarding — **all 4 steps are one file with a step index**, not 4 routes |
| `app/(auth)/index.tsx` | § Auth — **login and register are one file with a mode flag**, not 2 routes |

## Root

`app/_layout.tsx` — font loading and providers only. **Written.** Do not add UI to it.

## Count check

5 tabs + 8 details + 2 flows + 2 group layouts + root layout = **18 files under `app/`.**

```
find app -name '*.tsx' | wc -l   # must print 18
```

More than 18 means you invented a screen. Delete it before continuing.
