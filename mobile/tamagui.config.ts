import { createAnimations } from '@tamagui/animations-react-native'
import { createFont, createTamagui, createTokens } from 'tamagui'

const color = {
  /** Page background. */
  kertas: '#FFFFFF',
  /** Second neutral: panels, progress tracks, unselected segments. */
  lapis: '#F1F4F2',
  tinta: '#18251F',
  /** Actions, links, selection. */
  terjaga: '#006B5E',
  /** The safe-to-spend panel. Nothing else is filled with it. */
  terjagaTua: '#00574D',
  terjagaMuda: '#E2EFEC',
  /** Secondary text on terjagaTua. */
  terjagaTeks: '#CFE5E0',
  /** Bar segments on terjagaTua: bills, then savings and buffer. */
  porsiTagihan: '#8FC1B7',
  porsiTabungan: '#4E978B',
  /** Savings progress and AI suggestions, as a fill. Too light for text. */
  leluasa: '#D2A21B',
  /** Text in the same role. */
  leluasaTeks: '#7A5B00',
  leluasaMuda: '#FBF4E0',
  kulit: '#56635C',
  peringatan: '#B3362F',
  peringatanMuda: '#FBEDEC',
  white: '#FFFFFF',
  putih: '#FFFFFF',
  hairline: '#DFE4E1',
  /** Input borders: 3:1 against the page. */
  garis: '#87938D',
  tekan: '#E8EDEA',
  kulitTrack: '#87938D',
}

// Derives a lighter/darker shade of a hex color. Positive `amount` lightens
// (mixes toward white), negative darkens (mixes toward black) — used to
// generate hover/press/focus state colors from the named palette above
// without hand-picking a second hex value for every interaction state.
function shade(hex: string, amount: number): string {
  const clamp = (n: number) => Math.max(0, Math.min(255, n))
  const num = Number.parseInt(hex.slice(1), 16)
  const r = (num >> 16) & 0xff
  const g = (num >> 8) & 0xff
  const b = num & 0xff
  const mix = (channel: number) =>
    amount >= 0 ? channel + (255 - channel) * amount : channel * (1 + amount)
  const toHex = (n: number) => clamp(Math.round(mix(n))).toString(16).padStart(2, '0')
  return `#${toHex(r)}${toHex(g)}${toHex(b)}`
}

const tokens = createTokens({
  color,
  space: {
    0: 0,
    0.5: 2,
    0.75: 3,
    1: 4,
    1.25: 5,
    1.5: 6,
    2: 8,
    2.5: 10,
    3: 12,
    3.5: 14,
    4: 16,
    4.5: 18,
    5: 20,
    5.5: 22,
    6: 24,
    6.5: 26,
    7: 28,
    8: 32,
    true: 16,
  },
  size: {
    0: 0,
    1: 4,
    2: 8,
    3: 12,
    4: 16,
    5: 20,
    6: 24,
    8: 32,
    touch: 44,
    header: 56,
    avatar: 30,
    toggleW: 44,
    toggleH: 26,
    true: 16,
  },
  radius: {
    0: 0,
    1: 3,
    1.5: 4,
    2: 6,
    3: 8,
    4: 12,
    chip: 14,
    round: 999,
    true: 8,
  },
  zIndex: { 0: 0, 1: 100, 2: 200, true: 0 },
})

// One family for everything. All its digits have the same width, so amounts line
// up in lists without a monospaced face.
const bodyFont = createFont({
  family: 'HankenGrotesk_400Regular',
  size: { 1: 13, 2: 13, 3: 14, 4: 15, 5: 16, 6: 18, 7: 28, true: 16 },
  weight: { 4: '400', 5: '500', 6: '600', 7: '700' },
  lineHeight: { 1: 18, 2: 18, 3: 20, 4: 21, 5: 23, 6: 24, 7: 34, true: 23 },
  letterSpacing: { 1: 0, true: 0 },
  face: {
    '400': { normal: 'HankenGrotesk_400Regular' },
    '500': { normal: 'HankenGrotesk_500Medium' },
    '600': { normal: 'HankenGrotesk_600SemiBold' },
    '700': { normal: 'HankenGrotesk_700Bold' },
  },
})

const lightTheme = {
  // Base surface + text
  background: tokens.color.kertas,
  backgroundHover: shade(color.kertas, -0.03),
  backgroundPress: shade(color.kertas, -0.06),
  backgroundFocus: shade(color.kertas, -0.03),
  color: tokens.color.tinta,
  colorHover: tokens.color.tinta,
  colorPress: tokens.color.tinta,
  colorFocus: tokens.color.tinta,
  placeholderColor: tokens.color.kulit,
  outlineColor: shade(color.terjaga, 0.35),

  borderColor: tokens.color.garis,
  borderColorHover: shade(color.garis, -0.1),
  borderColorPress: tokens.color.terjaga,
  borderColorFocus: tokens.color.terjaga,

  // Primary action (buttons, links)
  primary: tokens.color.terjaga,
  primaryHover: shade(color.terjaga, 0.08),
  primaryPress: shade(color.terjaga, -0.12),
  primaryFocus: shade(color.terjaga, 0.08),
  primaryText: tokens.color.white,

  // Secondary text/hairlines
  accent: tokens.color.leluasa,
  kulit: tokens.color.kulit,

  // Error state
  danger: tokens.color.peringatan,
  dangerHover: shade(color.peringatan, 0.08),
  dangerPress: shade(color.peringatan, -0.12),

  white: tokens.color.white,
}

export const config = createTamagui({
  animations: createAnimations({
    quick: { type: 'timing', duration: 120 },
    medium: { type: 'timing', duration: 200 },
  }),
  defaultFont: 'body',
  fonts: { heading: bodyFont, body: bodyFont },
  tokens,
  themes: { light: lightTheme },
  media: {
    sm: { maxWidth: 767 },
    gtSm: { minWidth: 768 },
  },
})

export type AppConfig = typeof config

declare module 'tamagui' {
  // eslint-disable-next-line @typescript-eslint/no-empty-interface
  interface TamaguiCustomConfig extends AppConfig {}
}

export default config
