import { useState } from 'react'
import { YStack } from 'tamagui'
import { PasswordField } from '../components/PasswordField'
import { ErrorBanner } from '../components/ErrorBanner'
import { FieldLabel, Meta } from '../components/primitives'
import { chooseGoogleAccount, googleErrorMessage } from './google'
import { GoogleButton } from './GoogleButton'

/** Proves who is asking for something that cannot be undone. Null until it is given. */
export type Proof = { password: string } | { google_id_token: string } | null

/** The password, or a new sign-in for a user who registered with Google. */
export function IdentityProof({ id, hasPassword, proof, onChange }: { id: string; hasPassword: boolean; proof: Proof; onChange: (proof: Proof) => void }) {
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<unknown>(null)

  if (hasPassword) {
    return (
      <YStack gap="$1">
        <FieldLabel htmlFor={id}>Kata sandi</FieldLabel>
        <PasswordField
          id={id}
          accessibilityLabel="Kata sandi"
          value={proof && 'password' in proof ? proof.password : ''}
          onChangeText={(password) => onChange(password ? { password } : null)}
          textContentType="password"
          autoCapitalize="none"
        />
      </YStack>
    )
  }
  if (proof) return <Meta>Akun Google sudah dipilih.</Meta>
  return (
    <YStack gap="$2">
      <Meta>Pilih lagi akun Google yang kamu pakai untuk masuk.</Meta>
      {error ? <ErrorBanner>{googleErrorMessage(error)}</ErrorBanner> : null}
      <GoogleButton
        label="Konfirmasi dengan Google"
        pending={pending}
        onPress={() => {
          setPending(true)
          setError(null)
          chooseGoogleAccount()
            .then((account) => onChange(account && { google_id_token: account.idToken }), setError)
            .finally(() => setPending(false))
        }}
      />
    </YStack>
  )
}
