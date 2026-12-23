import { useState } from 'react'
import { XStack, YStack } from 'tamagui'
import { ErrorBanner } from '../components/ErrorBanner'
import {
  Body,
  ButtonLabel,
  Chip,
  ChipLabel,
  FieldLabel,
  Meta,
  PrimaryButton,
  SectionHeading,
} from '../components/primitives'
import { RupiahInput } from '../components/RupiahInput'
import { TextField } from '../components/TextField'
import { ACCOUNT_TYPES, accountTypeLabel } from './accountTypeLabels'
import { useCreateAccount } from './useCreateAccount'
import type { components } from '../api/client'

type AccountType = components['schemas']['AccountType']

export function AddAccountCard() {
  const [name, setName] = useState('')
  const [type, setType] = useState<AccountType>('cash')
  const [initialBalance, setInitialBalance] = useState(0)
  const createAccount = useCreateAccount()

  const canSubmit = name.trim().length > 0 && !createAccount.isPending

  return (
    <YStack gap="$5">
      <YStack gap="$1">
        <SectionHeading>Tambahkan akun pertamamu</SectionHeading>
        <Body color="$kulit">Transaksi dicatat ke sebuah akun, misalnya dompet atau rekening.</Body>
      </YStack>

      <YStack gap="$1">
        <FieldLabel htmlFor="account-name">Nama akun</FieldLabel>
        <TextField
          id="account-name"
          value={name}
          onChangeText={setName}
          placeholder="Contoh: Dompet, BCA"
        />
      </YStack>

      <YStack gap="$2">
        <FieldLabel htmlFor="account-type">Jenis akun</FieldLabel>
        <XStack gap="$2" flexWrap="wrap">
          {ACCOUNT_TYPES.map((option) => (
            <Chip
              key={option}
              selected={type === option}
              hitSlop={4}
              accessibilityRole="radio"
              accessibilityState={{ checked: type === option }}
              onPress={() => setType(option)}
            >
              <ChipLabel selected={type === option}>{accountTypeLabel(option)}</ChipLabel>
            </Chip>
          ))}
        </XStack>
        {type === 'savings' ? <Meta>Saldo tabungan tidak dihitung sebagai aman belanja.</Meta> : null}
      </YStack>

      <YStack gap="$1">
        <FieldLabel htmlFor="account-balance">Saldo sekarang</FieldLabel>
        <RupiahInput id="account-balance" value={initialBalance} onChangeValue={setInitialBalance} />
      </YStack>

      {createAccount.isError ? (
        <ErrorBanner>Akun belum tersimpan. Periksa koneksimu, lalu coba lagi.</ErrorBanner>
      ) : null}
      <PrimaryButton
        disabled={!canSubmit}
        opacity={canSubmit ? 1 : 0.5}
        accessibilityState={{ disabled: !canSubmit }}
        onPress={() =>
          createAccount.mutate({
            name: name.trim(),
            type,
            currency: 'IDR',
            initial_balance: initialBalance,
            spendable: type !== 'savings',
          })
        }
      >
        <ButtonLabel color="$putih">{createAccount.isPending ? 'Menyimpan...' : 'Simpan akun'}</ButtonLabel>
      </PrimaryButton>
    </YStack>
  )
}
