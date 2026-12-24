import { useEffect, useState } from 'react'
import { XStack, YStack } from 'tamagui'
import { useCurrentUser } from '../../src/auth/useCurrentUser'
import { nextPayday } from '../../src/profile/nextPayday'
import { AppScreen } from '../../src/components/AppScreen'
import { ErrorBanner } from '../../src/components/ErrorBanner'
import { ErrorState, SkeletonRows } from '../../src/components/states'
import {
  Body,
  ButtonLabel,
  FieldLabel,
  LedgerRow,
  Meta,
  PrimaryButton,
  SectionHeading,
  Toggle,
} from '../../src/components/primitives'
import { RupiahInput } from '../../src/components/RupiahInput'
import { TextField } from '../../src/components/TextField'
import { formatDateID } from '../../src/format/date'
import { useUpdateProfile } from '../../src/profile/useUpdateProfile'

export default function ProfileScreen() {
  const { data: user, isError, isFetching, refetch } = useCurrentUser()
  const updateProfile = useUpdateProfile()

  const [initialized, setInitialized] = useState(false)
  const [displayName, setDisplayName] = useState('')
  const [paydayText, setPaydayText] = useState('')
  const [minimumBuffer, setMinimumBuffer] = useState(0)
  const [aiConsent, setAiConsent] = useState(false)

  useEffect(() => {
    if (user && !initialized) {
      /* eslint-disable react-hooks/set-state-in-effect -- one-time hydration
         of editable profile form state from the query result once it loads;
         not a per-render derived value. */
      setDisplayName(user.display_name)
      setPaydayText(String(user.payday))
      setMinimumBuffer(user.minimum_buffer)
      setAiConsent(user.ai_consent)
      setInitialized(true)
      /* eslint-enable react-hooks/set-state-in-effect */
    }
  }, [user, initialized])

  const payday = Number.parseInt(paydayText, 10)
  const paydayValid = payday >= 1 && payday <= 31
  const canSave = displayName.trim().length > 0 && paydayValid && !updateProfile.isPending

  function handleSaveProfile() {
    if (!user || !canSave) return
    updateProfile.mutate({
      display_name: displayName.trim(),
      currency: user.currency,
      timezone: user.timezone,
      payday,
      minimum_buffer: minimumBuffer,
      ai_consent: aiConsent,
    })
  }

  const nextPaydayLong = paydayValid
    ? formatDateID(nextPayday(payday, new Date()).toISOString())
    : null

  return (
    <AppScreen title="Profil & preferensi">
          {isError && !user ? (
            <ErrorState what="profil" onRetry={() => void refetch()} retrying={isFetching} />
          ) : !user || !initialized ? (
            <SkeletonRows />
          ) : (
            <YStack gap="$7">

              <YStack gap="$3">
                <SectionHeading>Identitas</SectionHeading>
                <YStack gap="$2">
                  <FieldLabel htmlFor="profile-name">
                    Nama tampilan
                  </FieldLabel>
                  <TextField
                    id="profile-name"
                    value={displayName}
                    onChangeText={setDisplayName}
                  />
                </YStack>
              </YStack>

              <YStack gap="$3">
                <SectionHeading>Gajian dan anggaran</SectionHeading>
                <YStack gap="$2">
                  <FieldLabel htmlFor="profile-payday">Tanggal gajian setiap bulan</FieldLabel>
                  <TextField
                    id="profile-payday"
                    keyboardType="number-pad"
                    value={paydayText}
                    maxLength={2}
                    onChangeText={(text) => setPaydayText(text.replace(/\D/g, ''))}
                  />
                  <Meta color={paydayValid ? '$kulit' : '$peringatan'}>
                    {paydayValid
                      ? `Kalau bulan itu tidak punya tanggal ini, gajian dihitung di hari terakhirnya. Gajian berikutnya: ${nextPaydayLong}.`
                      : 'Isi tanggal 1 sampai 31.'}
                  </Meta>
                </YStack>
                <YStack gap="$2">
                  <FieldLabel htmlFor="profile-buffer">Batas aman minimum</FieldLabel>
                  <RupiahInput id="profile-buffer" value={minimumBuffer} onChangeValue={setMinimumBuffer} />
                  <Meta>Selalu disisihkan dari perhitungan aman-belanja sebagai jaga-jaga.</Meta>
                </YStack>
              </YStack>

              <YStack
                gap="$3"
              >
                <SectionHeading>AI</SectionHeading>
                <XStack justifyContent="space-between" alignItems="center" gap="$3">
                  <YStack flex={1} gap="$1">
                    <Body>Izinkan rekomendasi AI</Body>
                    <Meta>
                      Angka usulan dihitung dengan aturan tetap; AI hanya membantu menyusun
                      penjelasannya. Perubahan anggaran tetap memerlukan persetujuanmu.
                    </Meta>
                  </YStack>
                  <Toggle accessibilityLabel="Izinkan rekomendasi AI" value={aiConsent} onValueChange={setAiConsent} />
                </XStack>
              </YStack>

              <YStack>
                <SectionHeading marginBottom="$2">Sistem</SectionHeading>
                <LedgerRow pv={13}>
                  <Body>Bahasa</Body>
                  <Body>Bahasa Indonesia</Body>
                </LedgerRow>
                <LedgerRow pv={13}>
                  <Body>Zona waktu</Body>
                  <Body>{user.timezone}</Body>
                </LedgerRow>
                <LedgerRow pv={13}>
                  <Body>Mata uang</Body>
                  <Body>{user.currency}</Body>
                </LedgerRow>
              </YStack>

              {updateProfile.isError ? (
                <ErrorBanner>Perubahan belum tersimpan. Coba lagi.</ErrorBanner>
              ) : updateProfile.isSuccess ? (
                <Body color="$terjaga" accessibilityLiveRegion="polite">
                  Perubahan disimpan.
                </Body>
              ) : null}
              <PrimaryButton
                disabled={!canSave}
                opacity={canSave ? 1 : 0.5}
                onPress={handleSaveProfile}
              >
                <ButtonLabel color="$putih">
                  {updateProfile.isPending ? 'Menyimpan...' : 'Simpan perubahan'}
                </ButtonLabel>
              </PrimaryButton>
            </YStack>
          )}
    </AppScreen>
  )
}
