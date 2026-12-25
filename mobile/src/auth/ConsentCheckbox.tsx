import { Check } from '@tamagui/lucide-icons-2'
import { Checkbox, XStack } from 'tamagui'
import { Meta } from '../components/primitives'

export function ConsentCheckbox({ id, checked, onChange }: { id: string; checked: boolean; onChange: (checked: boolean) => void }) {
  return (
    <XStack alignItems="center" gap="$3">
      <Checkbox
        id={id}
        size="$6"
        hitSlop={12}
        accessibilityLabel="Setujui Ketentuan Layanan dan Kebijakan Privasi"
        checked={checked}
        onCheckedChange={(value) => onChange(value === true)}
        backgroundColor={checked ? '$primary' : undefined}
        borderColor="$kulit"
      >
        <Checkbox.Indicator>
          <Check color="$putih" />
        </Checkbox.Indicator>
      </Checkbox>
      <Meta flexShrink={1}>
        Saya menyetujui{' '}
        <Meta color="$primary" textDecorationLine="underline">
          Ketentuan Layanan
        </Meta>{' '}
        dan{' '}
        <Meta color="$primary" textDecorationLine="underline">
          Kebijakan Privasi
        </Meta>
      </Meta>
    </XStack>
  )
}
