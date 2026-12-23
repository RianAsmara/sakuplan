import * as React from "react"
import Svg, { type SvgProps } from "react-native-svg"

export type Tone = "line"
export type IconColors = Partial<Record<Tone, string>>

/** The palette from icon-style.json: palette[theme][state][tone]. */
export const palette = {
  "light": {
    "default": {
      "line": "#66736C"
    },
    "hover": {
      "line": "#18251F"
    },
    "active": {
      "line": "#006B5E"
    },
    "disabled": {
      "line": "#AEB9B2"
    }
  }
} as const

const FALLBACK_OPACITY: Record<string, number> = {"line": 1}

export interface IconProps extends SvgProps {
  /** Width and height. Default 24. */
  size?: number
  /** Paint every tone in one color (secondary tones keep their fallback opacity). */
  color?: string
  /** Exact color per tone, e.g. palette.light.active. Wins over `color`. */
  colors?: IconColors
  /** Accessible name. Without it the icon is hidden from screen readers. */
  title?: string
}

export type Icon = React.ForwardRefExoticComponent<IconProps & React.RefAttributes<Svg>>

type ToneResolver = (tone: Tone) => { color: string; opacity: number }

export function createIcon(displayName: string, render: (t: ToneResolver) => React.ReactNode): Icon {
  const Component = React.forwardRef<Svg, IconProps>(function GeneratedIcon(
    { size = 24, color, colors, title, children, ...props },
    ref,
  ) {
    const t: ToneResolver = (tone) => {
      const exact = colors?.[tone]
      if (exact) return { color: exact, opacity: 1 }
      if (color) return { color, opacity: FALLBACK_OPACITY[tone] ?? 1 }
      return { color: (palette.light.default as Record<string, string>)[tone], opacity: 1 }
    }
    const a11y = title
      ? { accessible: true, accessibilityRole: "image" as const, accessibilityLabel: title }
      : { accessibilityElementsHidden: true, importantForAccessibility: "no-hide-descendants" as const }
    return (
      <Svg ref={ref} width={size} height={size} viewBox="0 0 24 24" {...a11y} {...props}>
        {render(t)}
        {children}
      </Svg>
    )
  })
  Component.displayName = displayName
  return Component
}
