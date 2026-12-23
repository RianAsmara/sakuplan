import { Input, type InputProps } from 'tamagui'
import { inputStyle } from './primitives'

// Tamagui's default (non-`unstyled`) styled pipeline for `Input` fails to
// paint typed text at all on this stack (react-native 0.86.2 + Fabric +
// tamagui 2.6.3) — confirmed by comparing against a bare react-native
// TextInput bound to the same state, which renders correctly. `unstyled`
// bypasses that broken pipeline; the props below reproduce the visual
// design the default pipeline was supposed to provide.
export function TextField(props: InputProps) {
  return (
    <Input
      unstyled
      {...inputStyle}
      placeholderTextColor="$kulit"
      focusStyle={{ borderColor: '$terjaga', borderWidth: 2, margin: -1 }}
      {...props}
    />
  )
}
