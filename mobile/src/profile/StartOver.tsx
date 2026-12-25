import { useState } from 'react'
import { XStack, YStack } from 'tamagui'
import type { ApiError } from '../api/errors'
import { ErrorBanner } from '../components/ErrorBanner'
import { PasswordField } from '../components/PasswordField'
import { Body, ButtonLabel, FieldLabel, PrimaryButton, SecondaryButton, SectionHeading } from '../components/primitives'
import { TextField } from '../components/TextField'
import { START_OVER_CONFIRMATION, useStartOver } from './useStartOver'

function message(error: ApiError): string {
  if (error.status === 403) return 'Kata sandi salah. Datamu belum dihapus.'
  if (error.status === 429) return 'Terlalu banyak percobaan. Tunggu beberapa menit, lalu coba lagi.'
  if (error.outcomeUnknown) return 'Belum ada jawaban dari server, jadi datamu mungkin sudah terhapus. Periksa koneksimu, lalu coba lagi.'
  return 'Datamu belum dihapus. Coba lagi.'
}

/** Erases the user's own records and keeps the login. */
export function StartOver() {
  const start = useStartOver()
  const [confirming, setConfirming] = useState(false)
  const [word, setWord] = useState('')
  const [password, setPassword] = useState('')
  const ready = word === START_OVER_CONFIRMATION && password.length > 0 && !start.isPending
  const cancel = () => {
    setConfirming(false)
    setWord('')
    setPassword('')
    start.reset()
  }

  return (
    <YStack gap="$3">
      <SectionHeading>Mulai dari awal</SectionHeading>
      <Body>
        Semua akun uang, transaksi, tagihan, target, anggaran, kategori buatanmu, dan notifikasi dihapus. Kamu tetap bisa masuk dengan email dan kata sandi yang sama, lalu mengisi rencana pertama lagi.
      </Body>
      {confirming ? (
        <>
          <Body fontWeight="600">Ini tidak bisa dibatalkan. Kalau datanya masih diperlukan, ekspor dulu.</Body>
          <YStack gap="$1">
            <FieldLabel htmlFor="start-over-word">{`Ketik ${START_OVER_CONFIRMATION}`}</FieldLabel>
            <TextField
              id="start-over-word"
              accessibilityLabel={`Ketik ${START_OVER_CONFIRMATION}`}
              value={word}
              onChangeText={setWord}
              autoCapitalize="characters"
              autoCorrect={false}
            />
          </YStack>
          <YStack gap="$1">
            <FieldLabel htmlFor="start-over-password">Kata sandi</FieldLabel>
            <PasswordField
              id="start-over-password"
              accessibilityLabel="Kata sandi"
              value={password}
              onChangeText={setPassword}
              textContentType="password"
              autoCapitalize="none"
            />
          </YStack>
          {start.isError ? <ErrorBanner>{message(start.error)}</ErrorBanner> : null}
          <XStack gap="$2">
            <SecondaryButton flex={1} disabled={start.isPending} onPress={cancel}>
              <ButtonLabel color="$terjagaTua">Batal</ButtonLabel>
            </SecondaryButton>
            <PrimaryButton
              flex={1}
              backgroundColor="$peringatan"
              disabled={!ready}
              opacity={ready ? 1 : 0.5}
              accessibilityState={{ disabled: !ready }}
              onPress={() => {
                if (ready) start.mutate(password)
              }}
            >
              <ButtonLabel color="$putih">{start.isPending ? 'Menghapus...' : 'Hapus semua data'}</ButtonLabel>
            </PrimaryButton>
          </XStack>
        </>
      ) : (
        <SecondaryButton backgroundColor="$peringatanMuda" onPress={() => setConfirming(true)}>
          <ButtonLabel color="$peringatan">Kosongkan data</ButtonLabel>
        </SecondaryButton>
      )}
    </YStack>
  )
}
