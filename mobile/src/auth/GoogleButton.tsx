import { Image } from 'react-native'
import { ButtonLabel, SecondaryButton } from '../components/primitives'

/** White with Google's own mark, as its branding guidelines ask. */
export function GoogleButton({ label = 'Lanjutkan dengan Google', pending, disabled, onPress }: { label?: string; pending?: boolean; disabled?: boolean; onPress: () => void }) {
  const off = disabled || pending
  return (
    <SecondaryButton
      gap="$3"
      backgroundColor="$putih"
      borderWidth={1}
      borderColor="#747775"
      disabled={off}
      opacity={off ? 0.5 : 1}
      accessibilityState={{ disabled: off }}
      onPress={onPress}
    >
      <Image source={require('../../assets/google-g.png')} style={{ width: 20, height: 20 }} accessibilityIgnoresInvertColors />
      <ButtonLabel color="#1F1F1F">{pending ? 'Memuat...' : label}</ButtonLabel>
    </SecondaryButton>
  )
}
