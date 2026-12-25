import type { ReactNode } from 'react'
import { Label, styled, Text, XStack, YStack, View, type GetProps } from 'tamagui'
import { scaleForTablet } from '../theme/responsive'

/**
 * The whole type system, as components. Screens never set fontFamily, fontSize or
 * fontWeight by hand. One family, Hanken Grotesk; size and weight carry the roles.
 * Nothing is smaller than 13 and nothing is set in capitals. See docs/DESIGN.md.
 */

/** A size with its line height, plus the scaled-up pair for tablets. */
function type(fontSize: number, lineHeight: number) {
  return {
    fontSize,
    lineHeight,
    $gtSm: { fontSize: scaleForTablet(fontSize), lineHeight: scaleForTablet(lineHeight) },
  } as const
}

const base = { fontFamily: '$body', color: '$tinta' } as const

// --- Titles ---

export const Wordmark = styled(Text, {
  ...base,
  fontWeight: '700',
  color: '$terjaga',
  variants: { size: { s: type(20, 26), l: type(32, 38) } } as const,
  defaultVariants: { size: 's' },
})

/** Tab screens and the auth screens. */
export const TabTitle = styled(Text, { ...base, fontWeight: '700', letterSpacing: -0.3, ...type(28, 34) })

/** Sub-screen header, one line. */
export const DetailTitle = styled(Text, {
  ...base,
  fontWeight: '600',
  numberOfLines: 1,
  ellipsizeMode: 'tail',
  ...type(18, 24),
})

export const SectionHeading = styled(Text, { ...base, fontWeight: '700', ...type(18, 24) })

/** Quiet heading over a group of menu rows. */
export const GroupLabel = styled(Text, { ...base, fontWeight: '600', color: '$kulit', ...type(14, 20) })

// --- Text ---

export const Body = styled(Text, { ...base, fontWeight: '400', ...type(16, 23) })
export const BodyS = styled(Text, { ...base, fontWeight: '400', ...type(15, 21) })
export const Meta = styled(Text, { ...base, fontWeight: '400', color: '$kulit', ...type(14, 20) })
export const MetaS = styled(Text, { ...base, fontWeight: '400', color: '$kulit', ...type(13, 18) })

/**
 * Every rupiah figure. Pass text already formatted by `formatRupiah`. Figures shrink
 * to fit rather than wrap or lose digits.
 */
export const Amount = styled(Text, {
  ...base,
  fontWeight: '600',
  numberOfLines: 1,
  adjustsFontSizeToFit: true,
  variants: {
    size: {
      s: type(14, 20),
      m: type(16, 23),
      l: type(18, 24),
      xl: { ...type(30, 36), fontWeight: '700', letterSpacing: -0.5 },
      hero: { ...type(52, 58), fontWeight: '700', letterSpacing: -1.2 },
    },
  } as const,
  defaultVariants: { size: 'm' },
})

/** Form label wired to its input's `id`. */
export function FieldLabel({ htmlFor, children }: { htmlFor: string; children: ReactNode }) {
  return (
    <Label htmlFor={htmlFor} fontFamily="$body" fontWeight="600" color="$tinta" {...type(15, 21)}>
      {children}
    </Label>
  )
}

// --- Layout ---

/** Main-app screen body. */
export const Screen = styled(YStack, {
  flex: 1,
  backgroundColor: '$kertas',
  paddingHorizontal: 20,
  paddingTop: 20,
  paddingBottom: 28,
  $gtSm: { paddingHorizontal: 24, paddingTop: 24, paddingBottom: 32 },
})

/** Auth screens: wider gutters. */
export const FlowScreen = styled(YStack, {
  flex: 1,
  backgroundColor: '$kertas',
  paddingHorizontal: 24,
  paddingBottom: 24,
  $gtSm: { paddingHorizontal: 32, paddingBottom: 32 },
})

/** 1px horizontal rule. Applied as the TOP border of each list row. */
export const Hairline = styled(View, {
  height: 1,
  backgroundColor: '$hairline',
  alignSelf: 'stretch',
})

/** A list row with a hairline on top. `pv` is its vertical padding. */
export const LedgerRow = styled(XStack, {
  alignItems: 'center',
  justifyContent: 'space-between',
  borderTopWidth: 1,
  borderTopColor: '$hairline',
  variants: {
    pv: {
      ':number': (n) => ({ paddingVertical: n, $gtSm: { paddingVertical: n + 3 } }),
    },
  } as const,
  defaultVariants: { pv: 13 },
})

/** The form input. */
export const inputStyle = {
  borderWidth: 1,
  borderColor: '$garis',
  borderRadius: 10,
  backgroundColor: '$putih',
  paddingHorizontal: 14,
  paddingVertical: 13,
  fontFamily: '$body',
  fontSize: 16,
  color: '$tinta',
  $gtSm: {
    paddingHorizontal: 16,
    paddingVertical: 16,
    fontSize: scaleForTablet(16),
  },
} as const

/**
 * Compact inline-edit input. Used where a numeric field sits directly inside
 * a list row (Anggaran's "Ubah" editor) rather than a form — thinner border,
 * smaller radius/padding/type than `inputStyle`.
 */
export const compactInputStyle = {
  borderWidth: 1,
  borderColor: '$garis',
  borderRadius: 10,
  backgroundColor: '$putih',
  paddingHorizontal: 12,
  paddingVertical: 11,
  fontFamily: '$body',
  fontWeight: '500',
  fontSize: 16,
  color: '$tinta',
} as const

/** Primary action. Full-width brand green. */
export const PrimaryButton = styled(XStack, {
  role: 'button',
  alignItems: 'center',
  justifyContent: 'center',
  gap: 8,
  backgroundColor: '$terjaga',
  borderRadius: 10,
  minHeight: 50,
  paddingHorizontal: 16,
  paddingVertical: 12,
  pressStyle: { scale: 0.97 },
  transition: 'quick',
  $gtSm: { paddingVertical: 18 },
})

/** Secondary action. Tinted fill; its label is $terjagaTua. */
export const SecondaryButton = styled(XStack, {
  role: 'button',
  alignItems: 'center',
  justifyContent: 'center',
  gap: 8,
  borderRadius: 10,
  backgroundColor: '$terjagaMuda',
  minHeight: 50,
  paddingHorizontal: 16,
  paddingVertical: 12,
  pressStyle: { scale: 0.97 },
  transition: 'quick',
  $gtSm: { paddingVertical: 18 },
})

export const ButtonLabel = styled(Text, { ...base, fontWeight: '600', ...type(16, 22) })

/** The words of an action whose parent takes the touch. */
export const InlineLabel = styled(Text, { ...base, fontWeight: '600', color: '$terjaga', ...type(15, 21) })

/**
 * Text action on a row or under a field. Always give it a hitSlop up to 48, and
 * its own onPress: the pressStyle makes it take the touch, so a parent never
 * gets one on the words. Inside something that is pressed, use InlineLabel.
 */
export function InlineAction(props: GetProps<typeof PressableLabel> & { onPress: () => void }) {
  return <PressableLabel {...props} />
}
const PressableLabel = styled(InlineLabel, { pressStyle: { opacity: 0.6 } })

/** Selection chip, 40 tall. Pass hitSlop={4} or more to reach 48. */
export const Chip = styled(XStack, {
  alignItems: 'center',
  justifyContent: 'center',
  minHeight: 40,
  paddingHorizontal: 14,
  paddingVertical: 8,
  borderRadius: 20,
  borderWidth: 1,
  pressStyle: { scale: 0.95 },
  transition: 'quick',
  $gtSm: { minHeight: 44, paddingHorizontal: 16, paddingVertical: 10 },
  variants: {
    selected: {
      true: { backgroundColor: '$terjaga', borderColor: '$terjaga' },
      false: { backgroundColor: '$putih', borderColor: '$garis' },
    },
  } as const,
  defaultVariants: { selected: false },
})

export const ChipLabel = styled(Text, {
  ...base,
  fontWeight: '500',
  ...type(15, 20),
  variants: {
    selected: {
      true: { color: '$putih' },
      false: { color: '$tinta' },
    },
  } as const,
  defaultVariants: { selected: false },
})

/** One option of a segmented control. */
export const SegmentButton = styled(XStack, {
  role: 'button',
  alignItems: 'center',
  justifyContent: 'center',
  flex: 1,
  borderRadius: 10,
  minHeight: 46,
  paddingVertical: 10,
  pressStyle: { scale: 0.97 },
  transition: 'quick',
  variants: {
    selected: {
      true: { backgroundColor: '$terjaga' },
      false: { backgroundColor: '$lapis' },
    },
  } as const,
  defaultVariants: { selected: false },
})

/** On/off switch. */
export function Toggle({
  value,
  onValueChange,
  accessibilityLabel,
}: {
  value: boolean
  onValueChange: (next: boolean) => void
  accessibilityLabel?: string
}) {
  return (
    <XStack
      width={48}
      height={28}
      borderRadius={14}
      padding={3}
      backgroundColor={value ? '$terjaga' : '$kulitTrack'}
      onPress={() => onValueChange(!value)}
      hitSlop={{ top: 10, bottom: 10 }}
      accessibilityRole="switch"
      accessibilityLabel={accessibilityLabel}
      accessibilityState={{ checked: value }}
    >
      <View
        width={22}
        height={22}
        borderRadius={11}
        backgroundColor="$putih"
        marginLeft={value ? 20 : 0}
      />
    </XStack>
  )
}

export const SegmentLabel = styled(Text, {
  ...base,
  fontWeight: '600',
  ...type(15, 20),
  variants: {
    selected: {
      true: { color: '$putih' },
      false: { color: '$tinta' },
    },
  } as const,
  defaultVariants: { selected: false },
})
