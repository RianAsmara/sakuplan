import { useState } from 'react'
import { YStack } from 'tamagui'
import { ErrorBanner } from '../components/ErrorBanner'
import { Choices } from '../components/Choices'
import { ButtonLabel, FieldLabel, Meta, PrimaryButton, SecondaryButton } from '../components/primitives'
import { RupiahInput } from '../components/RupiahInput'
import { TextField } from '../components/TextField'
import { formatRupiah } from '../format/money'
import { ACCOUNT_TYPES, accountTypeLabel } from './accountTypeLabels'
import { useUpdateAccount } from './useChangeAccount'
import type { components } from '../api/client'

/** Corrects an account as if it had been entered this way from the start. */
export function EditAccount({
  account,
  balance,
  onClose,
}: {
  account: components['schemas']['Account']
  balance: number
  onClose: () => void
}) {
  const [name, setName] = useState(account.name)
  const [type, setType] = useState(account.type)
  const [opening, setOpening] = useState(account.initial_balance)
  const update = useUpdateAccount(account.id)
  const spendable = type === account.type ? account.spendable : type !== 'savings'
  const canSave = name.trim().length > 0 && !update.isPending

  return (
    <YStack gap="$5">
      <YStack gap="$1">
        <FieldLabel htmlFor="account-name">Nama akun</FieldLabel>
        <TextField id="account-name" value={name} onChangeText={setName} maxLength={100} />
      </YStack>
      <YStack gap="$2">
        <Choices
          id="account-type"
          label="Jenis akun"
          options={ACCOUNT_TYPES.map((value) => ({ value, label: accountTypeLabel(value) }))}
          value={type}
          onChange={setType}
        />
        {spendable ? null : <Meta>Saldo akun ini tidak dihitung sebagai aman belanja.</Meta>}
      </YStack>
      <YStack gap="$1">
        <FieldLabel htmlFor="account-opening">Saldo awal</FieldLabel>
        <RupiahInput id="account-opening" value={opening} onChangeValue={setOpening} />
        <Meta>
          {`Isi akun ini sebelum transaksi pertama dicatat. Saldo sekarang menjadi ${formatRupiah(balance + opening - account.initial_balance)}.`}
        </Meta>
      </YStack>
      {update.error ? (
        <ErrorBanner>
          {update.error.outcomeUnknown
            ? 'Belum ada jawaban dari server. Coba simpan lagi.'
            : 'Perubahan belum tersimpan. Periksa isiannya, lalu coba lagi.'}
        </ErrorBanner>
      ) : null}
      <PrimaryButton
        disabled={!canSave}
        opacity={canSave ? 1 : 0.5}
        accessibilityState={{ disabled: !canSave }}
        onPress={() => {
          if (!canSave) return
          update.mutate(
            { name: name.trim(), type, initial_balance: opening, spendable },
            { onSuccess: onClose },
          )
        }}
      >
        <ButtonLabel color="$putih">{update.isPending ? 'Menyimpan...' : 'Simpan perubahan'}</ButtonLabel>
      </PrimaryButton>
      <SecondaryButton onPress={onClose}>
        <ButtonLabel color="$terjagaTua">Batal</ButtonLabel>
      </SecondaryButton>
    </YStack>
  )
}
