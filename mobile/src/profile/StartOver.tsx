import { useState } from 'react'
import { XStack, YStack } from 'tamagui'
import { IdentityProof, type Proof } from '../auth/IdentityProof'
import { useCurrentUser } from '../auth/useCurrentUser'
import type { ApiError } from '../api/errors'
import { ErrorBanner } from '../components/ErrorBanner'
import { Body, ButtonLabel, FieldLabel, PrimaryButton, SecondaryButton, SectionHeading } from '../components/primitives'
import { TextField } from '../components/TextField'
import { START_OVER_CONFIRMATION, useStartOver } from './useStartOver'

function message(error: ApiError, hasPassword: boolean): string {
  if (error.status === 403) return `${hasPassword ? 'Kata sandi salah.' : 'Itu bukan akun Google yang kamu pakai untuk masuk, atau waktunya habis.'} Datamu belum dihapus.`
  if (error.status === 429) return 'Terlalu banyak percobaan. Tunggu beberapa menit, lalu coba lagi.'
  if (error.outcomeUnknown) return 'Belum ada jawaban dari server, jadi datamu mungkin sudah terhapus. Periksa koneksimu, lalu coba lagi.'
  return 'Datamu belum dihapus. Coba lagi.'
}

/** Erases the user's own records and keeps the login. */
export function StartOver() {
  const start = useStartOver()
  const [confirming, setConfirming] = useState(false)
  const [word, setWord] = useState('')
  const [proof, setProof] = useState<Proof>(null)
  const hasPassword = useCurrentUser().data?.has_password ?? true
  const ready = word === START_OVER_CONFIRMATION && proof !== null && !start.isPending
  const cancel = () => {
    setConfirming(false)
    setWord('')
    setProof(null)
    start.reset()
  }

  return (
    <YStack gap="$3">
      <SectionHeading>Mulai dari awal</SectionHeading>
      <Body>
        Semua akun uang, transaksi, tagihan, target, anggaran, kategori buatanmu, dan notifikasi dihapus. Kamu tetap bisa masuk seperti biasa, lalu mengisi rencana pertama lagi.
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
          <IdentityProof id="start-over-password" hasPassword={hasPassword} proof={proof} onChange={setProof} />
          {start.isError ? <ErrorBanner>{message(start.error, hasPassword)}</ErrorBanner> : null}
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
                if (!ready) return
                start.mutate(proof)
                // A Google token works once, so a next attempt needs a new one.
                if (!hasPassword) setProof(null)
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
