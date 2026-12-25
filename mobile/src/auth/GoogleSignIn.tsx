import { useState, type ReactNode } from 'react'
import { YStack } from 'tamagui'
import { ErrorBanner } from '../components/ErrorBanner'
import { PasswordField } from '../components/PasswordField'
import { Body, ButtonLabel, FieldLabel, Meta, PrimaryButton, SecondaryButton, TabTitle } from '../components/primitives'
import { ConsentCheckbox } from './ConsentCheckbox'
import { googleErrorMessage } from './google'
import { GoogleButton } from './GoogleButton'
import { useGoogleSignIn } from './useGoogleSignIn'

/**
 * The Google button above the form with an email and password. When the server
 * needs one more thing for the chosen account, that question replaces the form.
 */
export function GoogleSignIn({ title, children }: { title: ReactNode; children: ReactNode }) {
  const google = useGoogleSignIn()
  const [password, setPassword] = useState('')
  const [consent, setConsent] = useState(false)
  const { step, pending } = google
  const error = google.error && !pending ? <ErrorBanner>{googleErrorMessage(google.error)}</ErrorBanner> : null

  if (!step) {
    return (
      <>
        {title}
        {error}
        <GoogleButton pending={pending} onPress={google.choose} />
        <Meta textAlign="center">atau dengan email</Meta>
        {children}
      </>
    )
  }

  const linking = step.need === 'password'
  const ready = (linking ? password.length > 0 : consent) && !pending
  return (
    <>
      <YStack gap="$1">
        <TabTitle accessibilityRole="header">{linking ? 'Hubungkan Google' : 'Buat akun'}</TabTitle>
        <Body color="$kulit">
          {linking
            ? `Sudah ada akun SakuPlan untuk ${step.email}. Isi kata sandinya sekali ini. Setelah itu kamu bisa masuk dengan Google.`
            : `Akun SakuPlan baru untuk ${step.email}. Kamu masuk dengan Google, tanpa kata sandi.`}
        </Body>
      </YStack>
      {error}
      {linking ? (
        <YStack gap="$1">
          <FieldLabel htmlFor="google-password">Kata sandi SakuPlan</FieldLabel>
          <PasswordField id="google-password" accessibilityLabel="Kata sandi SakuPlan" value={password} onChangeText={setPassword} textContentType="password" />
        </YStack>
      ) : (
        <ConsentCheckbox id="google-consent" checked={consent} onChange={setConsent} />
      )}
      <PrimaryButton opacity={ready ? 1 : 0.5} disabled={!ready} accessibilityState={{ disabled: !ready }} onPress={() => ready && google.finish(password)}>
        <ButtonLabel color="$putih">{pending ? 'Memuat...' : linking ? 'Hubungkan dan masuk' : 'Buat akun'}</ButtonLabel>
      </PrimaryButton>
      <SecondaryButton
        disabled={pending}
        onPress={() => {
          setPassword('')
          setConsent(false)
          google.cancel()
        }}
      >
        <ButtonLabel color="$terjagaTua">Batal</ButtonLabel>
      </SecondaryButton>
    </>
  )
}
