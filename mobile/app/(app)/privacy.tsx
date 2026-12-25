import { useState } from 'react'
import { XStack, YStack } from 'tamagui'
import type { components } from '../../src/api/client'
import { DELETION_CONFIRMATION, isDeletionConfirmed } from '../../src/auth/deletionConfirmation'
import { useLogout } from '../../src/auth/useLogout'
import { useLogoutAll } from '../../src/auth/useLogoutAll'
import { useRequestAccountDeletion } from '../../src/auth/useRequestAccountDeletion'
import { ApiError } from '../../src/api/errors'
import { deletionErrorMessage } from '../../src/auth/deletionErrorMessage'
import { AppScreen } from '../../src/components/AppScreen'
import { PasswordField } from '../../src/components/PasswordField'
import { ErrorState, SkeletonRows } from '../../src/components/states'
import { ErrorBanner } from '../../src/components/ErrorBanner'
import {
  Body,
  FieldLabel,
  ButtonLabel,
  InlineLabel,
  LedgerRow,
  Meta,
  PrimaryButton,
  SecondaryButton,
  SectionHeading,
} from '../../src/components/primitives'
import { TextField } from '../../src/components/TextField'
import { StartOver } from '../../src/profile/StartOver'
import { useExportData } from '../../src/profile/useExportData'
import { deviceNameFromUserAgent } from '../../src/sessions/deviceName'
import { lastActiveLabel } from '../../src/sessions/lastActiveLabel'
import { useRevokeSession } from '../../src/sessions/useRevokeSession'
import { useSessions } from '../../src/sessions/useSessions'

type Session = components['schemas']['Session']

function SessionRow({
  session,
  revoking,
  onRevoke,
}: {
  session: Session
  revoking: boolean
  onRevoke: () => void
}) {
  const deviceName = deviceNameFromUserAgent(session.user_agent)
  return (
    <LedgerRow pv={8} gap="$3">
      <YStack flex={1}>
        <Body>{deviceName}</Body>
        <Meta>
          {lastActiveLabel(session.last_active_at, session.current, new Date())}
        </Meta>
      </YStack>
      {session.current ? null : (
        <XStack
          alignItems="center"
          minHeight={48}
          paddingLeft={12}
          pressStyle={{ opacity: 0.6 }}
          opacity={revoking ? 0.5 : 1}
          disabled={revoking}
          onPress={onRevoke}
          accessibilityRole="button"
          accessibilityLabel={`Keluar dari ${deviceName}`}
        >
          <InlineLabel color="$peringatan">{revoking ? 'Keluar...' : 'Keluar'}</InlineLabel>
        </XStack>
      )}
    </LedgerRow>
  )
}

function SessionsSection() {
  const sessions = useSessions()
  const revoke = useRevokeSession()
  const logout = useLogout()
  const logoutAll = useLogoutAll()
  const [confirmLogoutAll, setConfirmLogoutAll] = useState(false)

  return (
    <YStack gap="$3">
      <SectionHeading>Sesi aktif</SectionHeading>

      {revoke.isError ? <ErrorBanner>Gagal mengeluarkan perangkat. Coba lagi.</ErrorBanner> : null}

      {sessions.isLoading ? (
        <SkeletonRows rows={2} />
      ) : sessions.data && sessions.data.length > 0 ? (
        <YStack>
          {sessions.data.map((session) => (
            <SessionRow
              key={session.id}
              session={session}
              revoking={revoke.isPending && revoke.variables === session.id}
              onRevoke={() => revoke.mutate(session.id)}
            />
          ))}
        </YStack>
      ) : sessions.isError ? (
        <ErrorState what="sesi" onRetry={() => void sessions.refetch()} retrying={sessions.isFetching} />
      ) : (
        <Meta>Tidak ada sesi aktif.</Meta>
      )}

      {/* Below the list and independent of it: logging out must work even
          when the sessions request fails. */}
      <SecondaryButton
        disabled={logout.isPending}
        opacity={logout.isPending ? 0.5 : 1}
        onPress={() => logout.mutate()}
      >
        <ButtonLabel color="$terjagaTua">
          {logout.isPending ? 'Keluar...' : 'Keluar dari perangkat ini'}
        </ButtonLabel>
      </SecondaryButton>

      {confirmLogoutAll ? (
        <YStack gap="$2">
          <Body>Keluar dari semua perangkat, termasuk yang ini?</Body>
          <XStack gap="$2">
            <PrimaryButton
              flex={1}
              backgroundColor="$peringatan"
              disabled={logoutAll.isPending}
              opacity={logoutAll.isPending ? 0.5 : 1}
              onPress={() => logoutAll.mutate()}
            >
              <ButtonLabel color="$putih">
                {logoutAll.isPending ? 'Memproses...' : 'Ya, keluar'}
              </ButtonLabel>
            </PrimaryButton>
            <SecondaryButton flex={1} onPress={() => setConfirmLogoutAll(false)}>
              <ButtonLabel color="$terjagaTua">Batal</ButtonLabel>
            </SecondaryButton>
          </XStack>
        </YStack>
      ) : (
        <SecondaryButton
          backgroundColor="$peringatanMuda"
          onPress={() => setConfirmLogoutAll(true)}
        >
          <ButtonLabel color="$peringatan">Keluar dari semua perangkat</ButtonLabel>
        </SecondaryButton>
      )}
    </YStack>
  )
}

function ExportSection() {
  const exportData = useExportData()
  return (
    <YStack gap="$2">
      <SectionHeading>Data saya</SectionHeading>
      <SecondaryButton
        disabled={exportData.isPending}
        opacity={exportData.isPending ? 0.5 : 1}
        onPress={() => exportData.mutate()}
      >
        <ButtonLabel color="$terjagaTua">
          {exportData.isPending ? 'Menyiapkan ekspor...' : 'Ekspor data saya'}
        </ButtonLabel>
      </SecondaryButton>
      {exportData.data === true ? (
        <Meta>File ekspor tersimpan di folder yang kamu pilih.</Meta>
      ) : exportData.isError ? (
        <ErrorBanner>Gagal mengekspor data. Coba lagi.</ErrorBanner>
      ) : (
        <Meta>Pilih folder untuk menyimpan file JSON berisi datamu.</Meta>
      )}
    </YStack>
  )
}

function DeleteAccountSection() {
  const deletion = useRequestAccountDeletion()
  const [confirming, setConfirming] = useState(false)
  const [input, setInput] = useState('')
  const [password, setPassword] = useState('')
  const canDelete = isDeletionConfirmed(input) && password.length > 0 && !deletion.isPending

  return (
    <YStack gap="$3">
      <SectionHeading>Hapus akun</SectionHeading>
      <Body>
        Seluruh riwayat transaksi, anggaran, dan target tabunganmu ikut dihapus. Setelah
        dikonfirmasi, kamu langsung keluar dan tidak bisa masuk lagi.
      </Body>
      {confirming ? (
        <>
          <YStack gap="$1">
            <FieldLabel htmlFor="delete-confirm">{`Ketik ${DELETION_CONFIRMATION}`}</FieldLabel>
            <TextField
              id="delete-confirm"
              value={input}
              onChangeText={setInput}
              autoCapitalize="characters"
              autoCorrect={false}
            />
          </YStack>
          <YStack gap="$1">
            <FieldLabel htmlFor="delete-password">Kata sandi</FieldLabel>
            <PasswordField
              id="delete-password"
              value={password}
              onChangeText={setPassword}
              textContentType="password"
              autoCapitalize="none"
            />
          </YStack>
          {deletion.isError ? (
            <ErrorBanner>
              {deletionErrorMessage(deletion.error instanceof ApiError ? deletion.error.status : 500)}
            </ErrorBanner>
          ) : null}
          <XStack gap="$2">
            <SecondaryButton
              flex={1}
              onPress={() => {
                setConfirming(false)
                setInput('')
                setPassword('')
                deletion.reset()
              }}
            >
              <ButtonLabel color="$terjagaTua">Batal</ButtonLabel>
            </SecondaryButton>
            <PrimaryButton
              flex={1}
              backgroundColor="$peringatan"
              disabled={!canDelete}
              opacity={canDelete ? 1 : 0.5}
              accessibilityState={{ disabled: !canDelete }}
              onPress={() => {
                if (canDelete) deletion.mutate(password)
              }}
            >
              <ButtonLabel color="$putih">
                {deletion.isPending ? 'Menghapus...' : 'Hapus akun'}
              </ButtonLabel>
            </PrimaryButton>
          </XStack>
        </>
      ) : (
        <SecondaryButton backgroundColor="$peringatanMuda" onPress={() => setConfirming(true)}>
          <ButtonLabel color="$peringatan">Hapus akun</ButtonLabel>
        </SecondaryButton>
      )}
    </YStack>
  )
}

export default function PrivacyScreen() {
  return (
    <AppScreen title="Privasi & keamanan" gap="$8" paddingTop={8}>
      <SessionsSection />
      <ExportSection />
      <StartOver />
      <DeleteAccountSection />
    </AppScreen>
  )
}
