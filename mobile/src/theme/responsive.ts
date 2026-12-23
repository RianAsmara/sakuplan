const TABLET_TYPE_SCALE = 1.15

/** Scales a phone font size or line height for tablets. */
export function scaleForTablet(px: number): number {
  return Math.round(px * TABLET_TYPE_SCALE)
}
