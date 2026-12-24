import { XStack, YStack } from 'tamagui'
import { Chip, ChipLabel, FieldLabel } from './primitives'

/** Pick one of a few options, as chips under a label. */
export function Choices<T extends string>({
  label,
  id,
  options,
  value,
  onChange,
}: {
  label: string
  id: string
  options: { value: T; label: string }[]
  value: T | undefined
  onChange: (value: T) => void
}) {
  return (
    <YStack gap="$2">
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      <XStack gap="$2" flexWrap="wrap">
        {options.map((option) => (
          <Chip
            key={option.value}
            selected={value === option.value}
            hitSlop={4}
            accessibilityRole="radio"
            accessibilityState={{ checked: value === option.value }}
            onPress={() => onChange(option.value)}
          >
            <ChipLabel selected={value === option.value}>{option.label}</ChipLabel>
          </Chip>
        ))}
      </XStack>
    </YStack>
  )
}
