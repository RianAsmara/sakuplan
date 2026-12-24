import { Link } from 'expo-router'
import { useState } from 'react'
import { KeyboardAvoidingView, Platform } from 'react-native'
import { SafeAreaView } from 'react-native-safe-area-context'
import { getTokenValue, ScrollView, XStack, YStack } from 'tamagui'
import { ApiError } from '../../src/api/errors'
import { useLogin } from '../../src/auth/useLogin'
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

export default function LoginScreen() {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const login = useLogin()

  const status = login.error instanceof ApiError ? login.error.status : 500
  const errorMessage =
    status === 429
      ? 'Terlalu banyak percobaan. Tunggu beberapa menit, lalu coba lagi.'
      : status < 500
        ? 'Email atau kata sandi salah.'
        : 'Tidak bisa terhubung ke server. Periksa koneksimu, lalu coba lagi.'
  const canSubmit = email.trim().length > 0 && password.length > 0 && !login.isPending

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: getTokenValue('$kertas', 'color') }} edges={['top', 'bottom']}>
      <KeyboardAvoidingView style={{ flex: 1 }} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
        <ScrollView contentContainerStyle={{ flexGrow: 1 }} keyboardShouldPersistTaps="handled">
          <FlowScreen justifyContent="center" gap="$6">
            <Wordmark width="100%" maxWidth={440} alignSelf="center">SakuPlan</Wordmark>

            <YStack gap="$5" width="100%" maxWidth={440} alignSelf="center">
              <YStack gap="$1">
                <TabTitle accessibilityRole="header">Masuk</TabTitle>
                <Body color="$kulit">Lihat rata-rata yang aman kamu belanjakan per hari.</Body>
              </YStack>

              {login.isError ? (
                <ErrorBanner>{errorMessage}</ErrorBanner>
              ) : null}

              <YStack gap="$1">
                <FieldLabel htmlFor="login-email">
                  Email
                </FieldLabel>
                <TextField
                  id="login-email"
                  value={email}
                  onChangeText={setEmail}
                  autoCapitalize="none"
                  keyboardType="email-address"
                  textContentType="emailAddress"
                />
              </YStack>

              <YStack gap="$1">
                <FieldLabel htmlFor="login-password">
                  Kata sandi
                </FieldLabel>
                <PasswordField
                  id="login-password"
                  value={password}
                  onChangeText={setPassword}
                  textContentType="password"
                />
              </YStack>

              <PrimaryButton
                gap="$2"
                opacity={canSubmit ? 1 : 0.5}
                disabled={!canSubmit}
                accessibilityState={{ disabled: !canSubmit }}
                onPress={() => login.mutate({ email, password })}
              >
                <ButtonLabel color="$putih">
                  {login.isPending ? 'Memuat...' : 'Masuk'}
                </ButtonLabel>
              </PrimaryButton>

              <XStack justifyContent="center" gap="$2">
                <Meta>Belum punya akun?</Meta>
                <Link href="/(auth)/register">
                  <InlineAction hitSlop={14}>Daftar</InlineAction>
                </Link>
              </XStack>
            </YStack>
          </FlowScreen>
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  )
}
