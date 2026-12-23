# LAYOUT_TREES.md — node-by-node structure for every screen

The skeleton of each screen, in order, with the component that owns each node. Match the nesting
and the order exactly. Sizes, colors and copy live in **SCREENS.md § of the same number** — this
file is only about *what contains what*. Read both together; the tree does not replace the spec.

Convention: indentation = nesting · `?` = conditional node · `*` = repeated per item.

---

## 1. Beranda — `app/(tabs)/index.tsx` ★ written, use as the pattern

```
Screen (ScrollView inside)
  XStack  brand row, space-between, mb 18
    Wordmark
    XStack  gap 12, alignItems center
      Pressable → notifications
        Body "Notifikasi"
        ? View  6px peringatan dot          (unreadCount > 0)
      Pressable  44×44 hitbox → profile
        YStack  30×30 circle, terjaga border
          Amount  initial
  BodyS  greeting, mb 18
  Pressable → safe-to-spend
    DashedBox  p 20
      Body  label                           ← state table, § 3 of SCREENS.md
      Amount 42                             ← always fmtIDR(Math.abs(safeToday))
      Meta  supporting copy + " ›"
  XStack  summary pair, mb 20
    YStack flex 1 · Meta label · Amount 17
    Hairline  width 1, mx 16
    YStack flex 1 · Meta label · Amount 17
  ? YStack  Perlu perhatian                 (attentionItems.length > 0)
    SectionHeading
    YStack  radius 8, overflow hidden, peringatan tint
      * XStack  space-between, top border
        YStack  Body title · Meta detail (peringatan)
        YStack  alignItems flex-end, gap 6
          Amount 15
          InlineAction (peringatan)
  ? Pressable → goals                       (topGoal exists)
    DashedBox  p 14
      XStack  MetaS name · Amount 13 (leluasa)
      ProgressBar  goal variant
      Meta  "{contributed} dari {target}"
  YStack  Pengeluaran terbesar
    SectionHeading
    * LedgerRow pv 9 · Body name · Amount 14
  ? Pressable → ai-review                   (hasAi(state))
    DashedBox  leluasa border + tint
      Micro  "SARAN AI · MENUNGGU PERSETUJUAN"
      Body   count + "Tinjau rekomendasi ›"
```

## 2. Transaksi — `app/(tabs)/transaksi.tsx`

```
Screen (ScrollView inside)
  TabHeader  title="Transaksi"
  XStack  segmented control, gap 8
    Pressable flex 1 ×2  Pengeluaran / Pemasukan
  XStack  amount field (inputStyle, p 14)
    Amount 26 kulit  "Rp"
    TextInput  numeric, Amount 26 styling
  ? YStack  category chips                  (type === 'Pengeluaran')
    XStack  flexWrap wrap, gap 8
      * Pressable hitSlop → Chip + ChipLabel
  YStack  account chips                     (always — spendableAccounts)
    XStack  flexWrap wrap, gap 8
      * Pressable hitSlop → Chip + ChipLabel
  TextInput  note field
  PrimaryButton → ButtonLabel "Simpan", mb 24
  SectionHeading  "Riwayat"
  * LedgerRow pv 12
      YStack  Body description · MetaS "{date} · {category} · {account}"
      Amount 14                             ← terjaga + "+" when income
```

## 3. Anggaran — `app/(tabs)/anggaran.tsx`

```
Screen
  TabHeader  title="Anggaran" action=? "{n} saran AI ›"   (hasAi)
  * YStack  pv 14, hairline top
    XStack  Body name · Amount 13           ← peringatan when over
    ProgressBar  budget variant
    XStack  space-between
      Meta  summary line                    ← peringatan copy when over
      ? InlineAction "Ubah"                 (not editing)
      ? XStack  TextInput numeric · Pressable "Simpan"   (editing)
```

## 4. Laporan — `app/(tabs)/laporan.tsx`

```
Screen
  TabHeader  title="Laporan" description="Ringkasan kondisi keuanganmu"
  DashedBox  p 16, mb 24
    XStack  SectionHeading · Meta "Agustus (bulan berjalan)"
    Svg  viewBox 0 0 380 130, height 126
      Line ×3  gridlines
      Polyline  income (terjaga, solid)
      Polyline  expense (peringatan, dash 4 3)
    XStack  space-between · Micro ×6 month labels
    XStack  gap 16 legend · swatch + MetaS ×2
    XStack  borderTop, pt 12, space-between
      YStack ×3  MetaS label · Amount 14    ← net: terjaga ≥ 0, peringatan < 0
  SectionHeading  "Pengeluaran per kategori"
  * YStack  pv 10, hairline top
    XStack  Body name · Amount 14
    ProgressBar  report variant
```

## 5. Lainnya — `app/(tabs)/lainnya.tsx`

```
Screen
  TabHeader  title="Lainnya"
  * YStack  group (Akun / Perencanaan / Aplikasi)
    GroupLabel
    * Pressable → LedgerRow pv 14
        XStack gap 10  Icon 16 · Body label
        XStack  ? Amount/Meta count · Meta "›"
```

## 6. Akun & saldo — `app/accounts.tsx`

```
DetailHeader  title="Akun & saldo"
Screen
  YStack  Meta "Total saldo" · Amount 28    ← totalBalance, includes savings
  * LedgerRow pv 13
      YStack  Body name · MetaS type
      Amount 16
```

## 7. Tagihan berulang — `app/bills.tsx`

```
DetailHeader  title="Tagihan berulang"
Screen
  * LedgerRow pv 13
      YStack  Body name · Meta status line  ← 4-branch rule, § 7
      XStack gap 14
        Amount 15
        ? InlineAction "Tandai lunas"       (status !== 'paid')
```

## 8. Target tabungan — `app/goals.tsx`

```
DetailHeader  title="Target tabungan"
Screen
  * DashedBox  p 16, mb 12
      XStack  Body name · Amount 13 (leluasa)
      ProgressBar  goal variant
      Meta  "{contributed} dari {target} · target {deadlineLong}"
      ? SecondaryButton "Tambah Dana"                     (not contributing)
      ? XStack  TextInput numeric · Pressable "Simpan"    (contributing)
```

## 9. Rincian aman belanja — `app/safe-to-spend.tsx` ★ written, use as the pattern

```
DetailHeader  title="Rincian aman belanja"
Screen
  DashedBox  terjaga border + tint, p 18
    Meta "AMAN DIBELANJAKAN HARI INI" · Amount 36 · Meta divisor line
  Meta  "RINCIAN PERHITUNGAN"
  DashedBox  p 16
    YStack ×3  pv 8, DashedRule between · Body label · Amount 14
    YStack     pv 10, no rule · Body 500 "= Aman sampai gajian" · Amount 14 terjaga
```

## 10. Notifikasi — `app/notifications.tsx`

```
DetailHeader  title="Notifikasi"
Screen
  * Pressable → LedgerRow pv 14, gap 10     ← opacity .6 when read
      View  7px dot, mt 5, no shrink        ← peringatan unread / kulit read
      BodyS  text                           ← weight 500 unread / 400 read
```

## 11. Rekomendasi AI — `app/ai-review.tsx`

```
DetailHeader  title="Rekomendasi AI"
Screen
  Meta  disclaimer
  ? DashedBox  p 20, centered, empty copy   (suggestions.length === 0)
  * DashedBox  leluasa border + tint, p 16, mb 12
      Micro  "USULAN · {Kategori Baru|Ubah Alokasi}"
      Body   category name
      XStack ×2  borderTop, pv 7 · Meta label · Amount   ← "Usulan" value leluasa
      Meta   reason
      XStack gap 8  SecondaryButton "Tolak" flex 1 · PrimaryButton "Terapkan" flex 1
```

## 12. Privasi & keamanan — `app/privacy.tsx`

```
DetailHeader  title="Privasi & keamanan"
Screen
  SectionHeading  "Sesi aktif"
  * LedgerRow pv 13
      YStack  Body device · MetaS last-active
      ? XStack gap 5  LogOut 13 · InlineAction "Keluar" (peringatan)   (not current session)
  SectionHeading  "Data"
  InlineAction  "Ekspor data saya ›"
  ? Meta  confirmation copy                 (export requested)
  SectionHeading  "Zona bahaya" (peringatan)
  YStack  peringatan border + tint, radius 8, p 16
    ? YStack  Body copy · PrimaryButton (peringatan) "Hapus akun"   (step 1)
    ? YStack  Body copy · TextInput (mono) · PrimaryButton "Konfirmasi hapus"  (step 2)
                                            ← opacity .4 + disabled until input === 'HAPUS'
```

## 13. Profil & preferensi — `app/profile.tsx`

```
DetailHeader  title="Profil & preferensi"
Screen
  YStack  Identitas
    SectionHeading · XStack gap (User 14 + FieldLabel) · TextInput
  YStack  Gajian dan anggaran
    SectionHeading
    FieldLabel "TANGGAL GAJIAN SETIAP BULAN" · TextInput numeric · Meta helper + nextPaydayLong
    FieldLabel "BATAS AMAN MINIMUM" · XStack (Amount "Rp" + TextInput) · Meta helper
  YStack  AI, pb 24, hairline bottom
    SectionHeading
    XStack  space-between
      YStack flex 1  Body label · Meta explainer
      Pressable  44×26 track, radius 13 · View 20px knob   ← 150ms, left 3 → 21
  YStack  Sistem
    SectionHeading
    * LedgerRow pv 13  Body label · Body value   ← currency row uses Amount 13
```

## Onboarding — `app/(onboarding)/index.tsx`

```
FlowScreen
  Wordmark · FieldLabel "LANGKAH {n} DARI 4"   (mb 28)
  YStack flex 1  ← step body, switch on step index (1–4), see § Onboarding
  XStack gap 10, mt 16
    ? SecondaryButton flex 1 "Kembali"     (step > 1)
    PrimaryButton flex 2                   ← "Lanjut" steps 1–3, "Mulai Pakai SakuPlan" step 4
```

Onboarding inputs use the **dashed** border variant, not `inputStyle`.

## Auth — `app/(auth)/index.tsx`

```
FlowScreen
  InlineAction  "← Kembali"
  YStack  centered · Wordmark · BodyS tagline
  YStack  auth card: dashed, radius 12, white, shadow, p 24
    AuthHeading  "Masuk" | "Buat Akun"
    ? YStack  error banner, borderLeft 3 peringatan
    * YStack  field: XStack (Icon + FieldLabel) · TextInput
    PrimaryButton  gap 8, Icon + ButtonLabel
    XStack gap 12  Hairline flex 1 · Meta "atau" · Hairline flex 1
    SecondaryButton  white bg, Google mark 18 + ButtonLabel
    XStack  centered footer switch, mt 22   ← action word terjaga
```

Login and register are **one file with a mode flag.** The field list is the only structural
difference between them.
