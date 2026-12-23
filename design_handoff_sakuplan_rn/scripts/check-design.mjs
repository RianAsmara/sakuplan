#!/usr/bin/env node
/**
 * check-design.mjs — mechanical design-contract checks.
 *
 * Run from the app root:  node scripts/check-design.mjs
 *
 * These catch the drift that review keeps catching by hand. Passing does NOT mean a screen is
 * correct — it means it has not broken any rule a script can see. Correctness is LAYOUT_TREES.md
 * and STATES.md, checked by eye.
 */
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join, relative, basename } from 'node:path'

const ROOT = process.cwd()
const failures = []
const fail = (file, msg) => failures.push(`${file}: ${msg}`)

function walk(dir, out = []) {
  let entries
  try {
    entries = readdirSync(dir)
  } catch {
    return out
  }
  for (const e of entries) {
    const p = join(dir, e)
    if (statSync(p).isDirectory()) {
      if (e === 'node_modules' || e === '.git') continue
      walk(p, out)
    } else if (/\.(t|j)sx?$/.test(e)) out.push(p)
  }
  return out
}

const appFiles = walk(join(ROOT, 'app'))
const screenFiles = appFiles.filter((f) => !basename(f).startsWith('_layout'))
const allFiles = [...appFiles, ...walk(join(ROOT, 'components')), ...walk(join(ROOT, 'lib')), ...walk(join(ROOT, 'store'))]

// ---------------------------------------------------------------- 1. route manifest

const ALLOWED = new Set([
  'app/_layout.tsx',
  'app/(tabs)/_layout.tsx',
  'app/(tabs)/index.tsx',
  'app/(tabs)/transaksi.tsx',
  'app/(tabs)/anggaran.tsx',
  'app/(tabs)/laporan.tsx',
  'app/(tabs)/lainnya.tsx',
  'app/safe-to-spend.tsx',
  'app/accounts.tsx',
  'app/bills.tsx',
  'app/goals.tsx',
  'app/notifications.tsx',
  'app/ai-review.tsx',
  'app/privacy.tsx',
  'app/profile.tsx',
  'app/(onboarding)/_layout.tsx',
  'app/(onboarding)/index.tsx',
  'app/(auth)/_layout.tsx',
  'app/(auth)/index.tsx',
])

for (const f of appFiles) {
  const rel = relative(ROOT, f).split('\\').join('/')
  if (!ALLOWED.has(rel)) {
    fail(rel, 'route is not in ROUTES.md — invented screen. Delete it or ask before adding.')
  }
}

// ---------------------------------------------------------------- 2. no raw hex in screens

for (const f of screenFiles) {
  const rel = relative(ROOT, f).split('\\').join('/')
  const src = readFileSync(f, 'utf8')
  src.split('\n').forEach((line, i) => {
    if (line.trim().startsWith('//') || line.trim().startsWith('*')) return
    const hex = line.match(/#[0-9a-fA-F]{3,8}\b/g)
    if (hex) fail(rel, `line ${i + 1}: raw hex ${hex.join(', ')} — use a $token`)
    if (/rgba?\(/.test(line) && !/Google|4285F4/.test(line)) {
      fail(rel, `line ${i + 1}: raw rgba() — tint colors belong in tamagui.config.ts`)
    }
  })
}

// ---------------------------------------------------------------- 3. banned APIs everywhere

const BANNED = [
  [/\.toLocaleString\s*\(/, 'toLocaleString — use fmtIDR from lib/format'],
  [/Intl\.NumberFormat/, 'Intl.NumberFormat — not reliable on Hermes; use fmtIDR'],
  [/\.toLocaleDateString\s*\(/, 'toLocaleDateString — use fmtDateLong from lib/format'],
  [/borderStyle\s*:\s*['"]dashed/, "borderStyle: 'dashed' — use <DashedBox> / <DashedRule>"],
  [/StyleSheet\.create/, 'StyleSheet.create — this app styles with Tamagui props'],
  [/from\s+['"]react-native-linear-gradient/, 'no gradients in this design'],
]

for (const f of allFiles) {
  const rel = relative(ROOT, f).split('\\').join('/')
  if (/components\/DashedBox|lib\/format/.test(rel)) continue
  const src = readFileSync(f, 'utf8')
  src.split('\n').forEach((line, i) => {
    for (const [re, msg] of BANNED) {
      if (re.test(line)) fail(rel, `line ${i + 1}: ${msg}`)
    }
  })
}

// ---------------------------------------------------------------- 4. screens must not define components

for (const f of screenFiles) {
  const rel = relative(ROOT, f).split('\\').join('/')
  const src = readFileSync(f, 'utf8')
  if (/\bstyled\s*\(/.test(src)) {
    fail(rel, 'declares styled() — move it into components/primitives.tsx and import it')
  }
  if (/fontFamily\s*:/.test(src) || /fontFamily=/.test(src)) {
    fail(rel, 'sets fontFamily — use a typography primitive instead')
  }
  const fs = src.match(/fontSize[:=]\s*\{?\s*(\d+)/g)
  if (fs) fail(rel, `sets fontSize (${fs.length}×) — the type scale lives in primitives.tsx`)
}

// ---------------------------------------------------------------- 5. required imports per screen

const NEEDS = {
  'app/(tabs)/transaksi.tsx': ['TabHeader', 'Chip', 'digitsOnly', 'fmtIDR'],
  'app/(tabs)/anggaran.tsx': ['TabHeader', 'ProgressBar', 'budgetRows'],
  'app/(tabs)/laporan.tsx': ['TabHeader', 'ProgressBar', 'categoryBars'],
  'app/(tabs)/lainnya.tsx': ['TabHeader', 'GroupLabel', 'LedgerRow'],
  'app/accounts.tsx': ['DetailHeader', 'LedgerRow', 'totalBalance'],
  'app/bills.tsx': ['DetailHeader', 'billRows'],
  'app/goals.tsx': ['DetailHeader', 'ProgressBar', 'goalRows'],
  'app/notifications.tsx': ['DetailHeader', 'LedgerRow'],
  'app/ai-review.tsx': ['DetailHeader', 'DashedBox'],
  'app/privacy.tsx': ['DetailHeader', 'SectionHeading'],
  'app/profile.tsx': ['DetailHeader', 'FieldLabel'],
}

for (const [rel, names] of Object.entries(NEEDS)) {
  let src
  try {
    src = readFileSync(join(ROOT, rel), 'utf8')
  } catch {
    continue // not written yet
  }
  for (const n of names) {
    if (!new RegExp(`\\b${n}\\b`).test(src)) {
      fail(rel, `does not use ${n} — see COMPONENT_CONTRACT.md`)
    }
  }
}

// ---------------------------------------------------------------- 6. verbatim copy spot-checks

const COPY = {
  'app/(tabs)/index.tsx': ['Aman dibelanjakan hari ini', 'Batas harian terlampaui', 'Perlu perhatian'],
  'app/bills.tsx': ['Lewat jatuh tempo', 'Jatuh tempo hari ini', 'Lunas'],
  'app/ai-review.tsx': ['Ini rekomendasi, bukan angka final. Kamu yang memutuskan.'],
  'app/privacy.tsx': ['Zona bahaya', 'HAPUS'],
  'app/(tabs)/laporan.tsx': ['Ringkasan kondisi keuanganmu'],
}

for (const [rel, strings] of Object.entries(COPY)) {
  let src
  try {
    src = readFileSync(join(ROOT, rel), 'utf8')
  } catch {
    continue
  }
  for (const s of strings) {
    if (!src.includes(s)) fail(rel, `missing verbatim copy: "${s}"`)
  }
}

// ---------------------------------------------------------------- report

if (failures.length) {
  console.error(`\n✗ ${failures.length} design-contract violation(s):\n`)
  for (const f of failures) console.error('  ' + f)
  console.error('\nFix these before moving to the next screen.\n')
  process.exit(1)
}
console.log('✓ design contract checks passed')
