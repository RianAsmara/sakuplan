import { useState } from 'react'
import { Eye, EyeOff } from '@tamagui/lucide-icons-2'
import { XStack, type InputProps } from 'tamagui'
import { TextField } from './TextField'

/** A password field with a show/hide button. */
export function PasswordField(props: InputProps) {
  const [visible, setVisible] = useState(false)

  return (
    <XStack position="relative" alignItems="center" width="100%">
      <TextField {...props} secureTextEntry={!visible} flex={1} paddingRight={52} />
      <XStack
        position="absolute"
        right={0}
        top={0}
        bottom={0}
        width={48}
        alignItems="center"
        justifyContent="center"
        onPress={() => setVisible((v) => !v)}
        accessibilityRole="button"
        accessibilityLabel={visible ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'}
      >
        {visible ? <EyeOff size={20} color="$kulit" /> : <Eye size={20} color="$kulit" />}
      </XStack>
    </XStack>
  )
}
