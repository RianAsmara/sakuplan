import { Check } from '@tamagui/lucide-icons-2'
import { Link } from 'expo-router'
import { useState } from 'react'
import { KeyboardAvoidingView, Platform } from 'react-native'
import { SafeAreaView } from 'react-native-safe-area-context'
import { Checkbox, getTokenValue, ScrollView, XStack, YStack } from 'tamagui'
import { ApiError } from '../../src/api/errors'
import { useRegister } from '../../src/auth/useRegister'
import { ErrorBanner } from '../../src/components/ErrorBanner'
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
      <KeyboardAvoidingView style={{ flex: 1 }} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
        <ScrollView contentContainerStyle={{ flexGrow: 1 }} keyboardShouldPersistTaps="handled">
          <FlowScreen justifyContent="center" gap="$6">
            <Wordmark width="100%" maxWidth={440} alignSelf="center">SakuPlan</Wordmark>

            <YStack gap="$5" width="100%" maxWidth={440} alignSelf="center">
              <YStack gap="$1">
                <TabTitle accessibilityRole="header">Buat akun</TabTitle>
                <Body color="$kulit">Lihat rata-rata yang aman kamu belanjakan per hari.</Body>
              </YStack>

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

              <XStack alignItems="center" gap="$3">
                <Checkbox
                  id="register-consent"
                  size="$6"
                  hitSlop={12}
                  accessibilityLabel="Setujui Ketentuan Layanan dan Kebijakan Privasi"
                  checked={consentAccepted}
                  onCheckedChange={(value) => setConsentAccepted(value === true)}
                  backgroundColor={consentAccepted ? '$primary' : undefined}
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
                <Link href="/(auth)/login">
                  <InlineAction hitSlop={14}>Masuk</InlineAction>
                </Link>
              </XStack>
            </YStack>
          </FlowScreen>
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  )
}
