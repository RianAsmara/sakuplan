import { useRouter } from 'expo-router'
import { useState } from 'react'
import { SafeAreaView } from 'react-native-safe-area-context'
import { getTokenValue, XStack, YStack } from 'tamagui'
import { ApiError } from '../../src/api/errors'
import { useRegister } from '../../src/auth/useRegister'
import { ConsentCheckbox } from '../../src/auth/ConsentCheckbox'
import { GoogleSignIn } from '../../src/auth/GoogleSignIn'
import { ErrorBanner } from '../../src/components/ErrorBanner'
import { KeyboardScroll } from '../../src/components/KeyboardScroll'
import { PasswordField } from '../../src/components/PasswordField'
import {
  Body,
  ButtonLabel,
  FieldLabel,
  FlowScreen,
  InlineAction,
  Meta,
  PrimaryButton,
  TabTitle,
  Wordmark,
} from '../../src/components/primitives'
import { TextField } from '../../src/components/TextField'

export default function RegisterScreen() {
  const router = useRouter()
  const [displayName, setDisplayName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [consentAccepted, setConsentAccepted] = useState(false)
  const register = useRegister()

  const status = register.error instanceof ApiError ? register.error.status : 500
  const errorMessage =
    status === 409
      ? 'Email ini tidak bisa didaftarkan. Coba masuk dengan email ini.'
      : status < 500
        ? 'Pendaftaran ditolak. Periksa isiannya, lalu coba lagi.'
        : 'Tidak bisa terhubung ke server. Periksa koneksimu, lalu coba lagi.'
  const passwordsMatch = password.length > 0 && password === confirmPassword
  const canSubmit =
    displayName.trim().length > 0 &&
    email.trim().length > 0 &&
    password.length >= 12 &&
    passwordsMatch &&
    consentAccepted &&
    !register.isPending

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: getTokenValue('$kertas', 'color') }} edges={['top', 'bottom']}>
      <KeyboardScroll>
        <FlowScreen justifyContent="center" gap="$6">
          <Wordmark width="100%" maxWidth={440} alignSelf="center">SakuPlan</Wordmark>

          <YStack gap="$5" width="100%" maxWidth={440} alignSelf="center">
            <GoogleSignIn
              title={
                <YStack gap="$1">
                  <TabTitle accessibilityRole="header">Buat akun</TabTitle>
                  <Body color="$kulit">Lihat rata-rata yang aman kamu belanjakan per hari.</Body>
                </YStack>
              }
            >
              {register.isError ? (
                <ErrorBanner>{errorMessage}</ErrorBanner>
              ) : null}

              <YStack gap="$1">
                <FieldLabel htmlFor="register-name">
                  Nama
                </FieldLabel>
                <TextField id="register-name" value={displayName} onChangeText={setDisplayName} />
              </YStack>

              <YStack gap="$1">
                <FieldLabel htmlFor="register-email">
                  Email
                </FieldLabel>
                <TextField
                  id="register-email"
                  value={email}
                  onChangeText={setEmail}
                  autoCapitalize="none"
                  keyboardType="email-address"
                  textContentType="emailAddress"
                />
              </YStack>

              <YStack gap="$1">
                <FieldLabel htmlFor="register-password">
                  Kata sandi
                </FieldLabel>
                <PasswordField
                  id="register-password"
                  value={password}
                  onChangeText={setPassword}
                  textContentType="newPassword"
                />
              </YStack>

              <YStack gap="$1">
                <FieldLabel htmlFor="register-confirm">
                  Ulangi kata sandi
                </FieldLabel>
                <PasswordField
                  id="register-confirm"
                  value={confirmPassword}
                  onChangeText={setConfirmPassword}
                  textContentType="newPassword"
                />
                <Meta color={confirmPassword && !passwordsMatch ? '$peringatan' : '$kulit'}>
                  {confirmPassword && !passwordsMatch
                    ? 'Kedua kata sandi belum sama.'
                    : 'Minimal 12 karakter.'}
                </Meta>
              </YStack>

              <ConsentCheckbox id="register-consent" checked={consentAccepted} onChange={setConsentAccepted} />

              <PrimaryButton
                gap="$2"
                opacity={canSubmit ? 1 : 0.5}
                disabled={!canSubmit}
                accessibilityState={{ disabled: !canSubmit }}
                onPress={() => register.mutate({ email, password, displayName })}
              >
                <ButtonLabel color="$putih">
                  {register.isPending ? 'Memuat...' : 'Daftar'}
                </ButtonLabel>
              </PrimaryButton>

              <XStack justifyContent="center" gap="$2">
                <Meta>Sudah punya akun?</Meta>
                <InlineAction hitSlop={14} accessibilityRole="link" onPress={() => router.navigate('/(auth)/login')}>
                  Masuk
                </InlineAction>
              </XStack>
            </GoogleSignIn>
          </YStack>
        </FlowScreen>
      </KeyboardScroll>
    </SafeAreaView>
  )
}
