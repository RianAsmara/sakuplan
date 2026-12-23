import { useState } from 'react'
import { LogOut } from '@tamagui/lucide-icons-2'
import { KeyboardAvoidingView, Platform } from 'react-native'
import { SafeAreaView } from 'react-native-safe-area-context'
import { ScrollView, Spinner, XStack, YStack } from 'tamagui'
import type { components } from '../../src/api/client'
import { DELETION_CONFIRMATION, isDeletionConfirmed } from '../../src/auth/deletionConfirmation'
import { useLogout } from '../../src/auth/useLogout'
import { useLogoutAll } from '../../src/auth/useLogoutAll'
import { useRequestAccountDeletion } from '../../src/auth/useRequestAccountDeletion'
import { DetailHeader } from '../../src/components/AppHeader'
import { ErrorBanner } from '../../src/components/ErrorBanner'
import {
  BodyS,
  ButtonLabel,
  InlineAction,
  LedgerRow,
  Meta,
  MetaS,
  PrimaryButton,
  Screen,
  SecondaryButton,
  SectionHeading,
  compactInputStyle,
} from '../../src/components/primitives'
import { TextField } from '../../src/components/TextField'
import { useExportData } from '../../src/profile/useExportData'
import { deviceNameFromUserAgent } from '../../src/sessions/deviceName'
import { lastActiveLabel } from '../../src/sessions/lastActiveLabel'
import { useRevokeSession } from '../../src/sessions/useRevokeSession'
import { useSessions } from '../../src/sessions/useSessions'

type Session = components['schemas']['Session']

const HIT_SLOP = { top: 14, bottom: 14, left: 8, right: 8 }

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
    <LedgerRow pv={13} gap="$3">
      <YStack flex={1}>
        <BodyS>{deviceName}</BodyS>
        <MetaS marginTop="$0.5">
          {lastActiveLabel(session.last_active_at, session.current, new Date())}
        </MetaS>
      </YStack>
      {session.current ? null : (
        <XStack
          alignItems="center"
          gap={5}
          hitSlop={HIT_SLOP}
          pressStyle={{ opacity: 0.7 }}
          opacity={revoking ? 0.5 : 1}
          disabled={revoking}
          onPress={onRevoke}
          accessibilityRole="button"
          accessibilityLabel={`Keluar dari ${deviceName}`}
        >
          <LogOut size={13} color="$peringatan" />
          <InlineAction color="$peringatan">{revoking ? 'Keluar...' : 'Keluar'}</InlineAction>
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
        <YStack alignItems="center" paddingVertical="$3">
          <Spinner color="$terjaga" />
        </YStack>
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
        <Meta color="$peringatan">Gagal memuat sesi. Coba lagi nanti.</Meta>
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
        <ButtonLabel color="$tinta">
          {logout.isPending ? 'Keluar...' : 'Keluar dari perangkat ini'}
        </ButtonLabel>
      </SecondaryButton>

      {confirmLogoutAll ? (
        <YStack gap="$2">
          <Meta>Yakin ingin keluar dari semua perangkat?</Meta>
          <XStack gap="$2">
            <PrimaryButton
              flex={1}
              backgroundColor="$peringatan"
              disabled={logoutAll.isPending}
              opacity={logoutAll.isPending ? 0.5 : 1}
              onPress={() => logoutAll.mutate()}
            >
              <ButtonLabel color="$putih">
                {logoutAll.isPending ? 'Memproses...' : 'Ya, Keluar'}
              </ButtonLabel>
            </PrimaryButton>
            <SecondaryButton flex={1} onPress={() => setConfirmLogoutAll(false)}>
              <ButtonLabel color="$tinta">Batal</ButtonLabel>
            </SecondaryButton>
          </XStack>
        </YStack>
      ) : (
        <InlineAction
          color="$peringatan"
          textDecorationLine="underline"
          hitSlop={HIT_SLOP}
          onPress={() => setConfirmLogoutAll(true)}
        >
          Keluar dari semua perangkat
        </InlineAction>
      )}
    </YStack>
  )
}

function ExportSection() {
  const exportData = useExportData()
  return (
    <YStack gap="$2">
      <SectionHeading>Data</SectionHeading>
      <InlineAction
        alignSelf="flex-start"
        hitSlop={HIT_SLOP}
        disabled={exportData.isPending}
        opacity={exportData.isPending ? 0.5 : 1}
        onPress={() => exportData.mutate()}
      >
        {exportData.isPending ? 'Menyiapkan ekspor...' : 'Ekspor data saya ›'}
      </InlineAction>
      {exportData.data === true ? (
        <Meta>File ekspor tersimpan di folder yang kamu pilih.</Meta>
      ) : exportData.isError ? (
        <Meta color="$peringatan">Gagal mengekspor data. Coba lagi.</Meta>
      ) : (
        <Meta>Pilih folder untuk menyimpan file JSON berisi datamu.</Meta>
      )}
    </YStack>
  )
}

function DangerZone() {
  const deletion = useRequestAccountDeletion()
  const [confirming, setConfirming] = useState(false)
  const [input, setInput] = useState('')
  const canDelete = isDeletionConfirmed(input) && !deletion.isPending

  return (
    <YStack gap="$3">
      <SectionHeading color="$peringatan">Zona bahaya</SectionHeading>
      <YStack
        borderWidth={1.5}
        borderColor="$peringatan"
        backgroundColor="$peringatanFillSoft"
        borderRadius={8}
        padding="$4"
        gap="$2.5"
      >
        {confirming ? (
          <>
            <Meta color="$tinta">
              {`Ketik ${DELETION_CONFIRMATION} untuk konfirmasi. Tindakan ini tidak bisa dibatalkan.`}
            </Meta>
            <TextField
              {...compactInputStyle}
              borderColor="$peringatan"
              focusStyle={{ borderColor: '$peringatan' }}
              value={input}
              onChangeText={setInput}
              autoCapitalize="characters"
              autoCorrect={false}
              accessibilityLabel={`Ketik ${DELETION_CONFIRMATION} untuk konfirmasi`}
            />
            {deletion.isError ? (
              <ErrorBanner>Gagal menghapus akun. Akunmu belum dihapus. Coba lagi.</ErrorBanner>
            ) : null}
            <PrimaryButton
              backgroundColor="$peringatan"
              borderRadius={6}
              paddingVertical={12}
              disabled={!canDelete}
              opacity={canDelete ? 1 : 0.4}
              accessibilityState={{ disabled: !canDelete }}
              onPress={() => {
                if (canDelete) deletion.mutate()
              }}
            >
              <ButtonLabel compact color="$putih">
                {deletion.isPending ? 'Menghapus...' : 'Konfirmasi hapus'}
              </ButtonLabel>
            </PrimaryButton>
          </>
        ) : (
          <>
            <Meta color="$tinta">
              Menghapus akun akan menghapus seluruh riwayat transaksi, anggaran, dan target
              tabunganmu secara permanen.
            </Meta>
            <PrimaryButton
              backgroundColor="$peringatan"
              borderRadius={6}
              paddingVertical={12}
              onPress={() => setConfirming(true)}
            >
              <ButtonLabel compact color="$putih">
                Hapus akun
              </ButtonLabel>
            </PrimaryButton>
          </>
        )}
      </YStack>
    </YStack>
  )
}

export default function PrivacyScreen() {
  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: '#F7F8F4' }} edges={['top']}>
      <DetailHeader title="Privasi & keamanan" />
      <KeyboardAvoidingView
        style={{ flex: 1 }}
        behavior={Platform.OS === 'ios' ? 'padding' : undefined}
      >
        <ScrollView flex={1} backgroundColor="$kertas" keyboardShouldPersistTaps="handled">
          <Screen gap="$5">
            <SessionsSection />
            <ExportSection />
            <DangerZone />
          </Screen>
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  )
}
