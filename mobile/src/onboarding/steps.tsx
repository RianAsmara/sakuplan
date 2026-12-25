import { cloneElement, type ReactElement, type ReactNode } from 'react'
import { XStack, YStack } from 'tamagui'
import { ACCOUNT_TYPES, accountTypeLabel } from '../accounts/accountTypeLabels'
import { useAccountBalances } from '../accounts/useAccountBalances'
import type { components } from '../api/client'
import { DueDateFields } from '../bills/DueDateFields'
import { useCategories } from '../categories/useCategories'
import { Choices } from '../components/Choices'
import {
  Amount,
  Body,
  ButtonLabel,
  Chip,
  ChipLabel,
  FieldLabel,
  InlineAction,
  LedgerRow,
  Meta,
  SecondaryButton,
  SectionHeading,
} from '../components/primitives'
import { ErrorBanner } from '../components/ErrorBanner'
import { RupiahInput } from '../components/RupiahInput'
import { TextField } from '../components/TextField'
import { formatDateID, fromDateOnly } from '../format/date'
import { formatDateInput } from '../format/dateInput'
import { formatRupiah } from '../format/money'
import { nextPayday } from '../profile/nextPayday'
import {
  continuedGoal,
  COST_PRESETS,
  INSTALMENT_CATEGORY,
  isPayday,
  nearPayday,
  newId,
  openCosts,
  openGoals,
  payers,
  paydayOf,
  similarBill,
  toggleCost,
  togglePerson,
  type AccountRow,
  type CostRow,
  type Draft,
  type Known,
  type LargeRow,
  type Person,
  type Purpose,
} from './draft'

export interface StepProps {
  draft: Draft
  change: (patch: Partial<Draft>) => void
  known: Known
}

const YES_NO: { value: 'yes' | 'no'; label: string }[] = [
  { value: 'yes', label: 'Ya' },
  { value: 'no', label: 'Tidak' },
]

function Field({ id, label, hint, children }: { id: string; label: string; hint?: string; children: ReactElement<{ accessibilityLabel?: string }> }) {
  return (
    <YStack gap="$1">
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      {/* A label is not tied to its field in the app, so a screen reader needs the name on the field. */}
      {cloneElement(children, { accessibilityLabel: label })}
      {hint ? <Meta>{hint}</Meta> : null}
    </YStack>
  )
}

function DateField({ id, label, hint, value, onChange }: { id: string; label: string; hint?: string; value: string; onChange: (text: string) => void }) {
  return (
    <Field id={id} label={label} hint={hint}>
      <TextField
        id={id}
        keyboardType="number-pad"
        value={value}
        onChangeText={(text) => onChange(formatDateInput(text))}
        placeholder="Tanggal/bulan/tahun"
      />
    </Field>
  )
}

/** Chips of which any number can be on. */
function Ticks<T extends string>({ options, selected, onToggle }: { options: { value: T; label: string }[]; selected: T[]; onToggle: (value: T) => void }) {
  return (
    <XStack gap="$2" flexWrap="wrap">
      {options.map(({ value, label }) => {
        const on = selected.includes(value)
        return (
          <Chip key={value} selected={on} hitSlop={4} accessibilityRole="checkbox" accessibilityState={{ checked: on }} onPress={() => onToggle(value)}>
            <ChipLabel selected={on}>{label}</ChipLabel>
          </Chip>
        )
      })}
    </XStack>
  )
}

/** One entered item, with a way to take it out. */
function Entry({ title, onRemove, children }: { title: string; onRemove: () => void; children: ReactNode }) {
  return (
    <YStack gap="$4" paddingTop="$4" borderTopWidth={1} borderTopColor="$hairline">
      <XStack justifyContent="space-between" alignItems="center" gap="$3">
        <SectionHeading flex={1}>{title}</SectionHeading>
        <InlineAction color="$peringatan" hitSlop={14} onPress={onRemove} accessibilityRole="button" accessibilityLabel={`Hapus ${title}`}>
          Hapus
        </InlineAction>
      </XStack>
      {children}
    </YStack>
  )
}

function Add({ label, onPress }: { label: string; onPress: () => void }) {
  return (
    <SecondaryButton onPress={onPress}>
      <ButtonLabel color="$terjagaTua">{label}</ButtonLabel>
    </SecondaryButton>
  )
}

const replaceRow = <T extends { id: string }>(rows: T[], id: string, patch: Partial<T>): T[] =>
  rows.map((row) => (row.id === id ? { ...row, ...patch } : row))

const PURPOSES: { value: Purpose; label: string }[] = [
  { value: 'payday', label: 'Uang cukup sampai gajian' },
  { value: 'emergency', label: 'Punya dana darurat' },
  { value: 'saving', label: 'Menabung untuk sesuatu' },
  { value: 'debt', label: 'Melunasi utang' },
]

export function PurposeStep({ draft, change, known }: StepProps) {
  const open = openGoals(known)
  const continued = continuedGoal(draft, known)
  return (
    <YStack gap="$5">
      <Choices id="purpose" label="Pilih satu, atau lanjut kalau belum yakin" options={PURPOSES} value={draft.purpose} onChange={(purpose) => change({ purpose })} />
      {draft.purpose === 'saving' && open.length > 0 ? (
        <Choices
          id="goal-id"
          label="Target yang mana?"
          options={[...open.map((goal) => ({ value: goal.id, label: goal.name })), { value: 'new', label: 'Target baru' }]}
          value={draft.goalId}
          onChange={(goalId) => change({ goalId })}
        />
      ) : null}
      {continued ? (
        <Body>{`${continued.name} sudah tercatat, targetnya ${formatRupiah(continued.target_amount)}. Jumlah yang disisihkan bisa kamu isi di akhir.`}</Body>
      ) : null}
      {draft.purpose === 'saving' && !continued && (open.length === 0 || draft.goalId === 'new') ? (
        <Field id="goal-name" label="Menabung untuk apa?">
          <TextField id="goal-name" value={draft.goalName} onChangeText={(goalName) => change({ goalName })} maxLength={100} placeholder="Contoh: Motor" />
        </Field>
      ) : null}
      {!continued && (draft.purpose === 'emergency' || (draft.purpose === 'saving' && (open.length === 0 || draft.goalId === 'new'))) ? (
        <>
          <Field
            id="goal-target"
            label="Jumlah yang ingin dikumpulkan (Rp)"
            hint={draft.purpose === 'emergency' ? 'Boleh dikosongkan. Nanti diisi perkiraan: tagihan dan belanja pokokmu selama satu bulan.' : undefined}
          >
            <RupiahInput id="goal-target" value={draft.goalTarget} onChangeValue={(goalTarget) => change({ goalTarget })} />
          </Field>
          <DateField id="goal-date" label="Ingin tercapai kapan? (boleh kosong)" value={draft.goalDateText} onChange={(goalDateText) => change({ goalDateText })} />
        </>
      ) : null}
      {draft.purpose === 'debt' ? <Body>Masukkan cicilannya di pertanyaan tentang biaya, supaya uangnya disisihkan lebih dulu.</Body> : null}
    </YStack>
  )
}

const PEOPLE: { value: Person; label: string }[] = [
  { value: 'partner', label: 'Pasangan' },
  { value: 'children', label: 'Anak' },
  { value: 'parents', label: 'Orang tua' },
  { value: 'others', label: 'Saudara atau lainnya' },
]

export function PeopleStep({ draft, change }: StepProps) {
  const presets = COST_PRESETS.filter((preset) => !preset.person || draft.people.includes(preset.person))
  return (
    <YStack gap="$6">
      <YStack gap="$2">
        <Body fontWeight="600">Selain kamu sendiri</Body>
        <Ticks options={PEOPLE} selected={draft.people} onToggle={(person) => change(togglePerson(draft, person))} />
      </YStack>
      <YStack gap="$2">
        <Body fontWeight="600">Biaya yang kamu bayar setiap bulan</Body>
        <Ticks
          options={presets.map((preset) => ({ value: preset.name, label: preset.name }))}
          selected={draft.costs.map((cost) => cost.name)}
          onToggle={(name) => change(toggleCost(draft, COST_PRESETS.find((preset) => preset.name === name)!))}
        />
        <Meta>Jumlahnya ditanya nanti. Biaya lain bisa ditambahkan di sana.</Meta>
      </YStack>
    </YStack>
  )
}

export function PaydayStep({ draft, change, known }: StepProps) {
  const payday = paydayOf(draft)
  const valid = payday >= 1 && payday <= 31
  const near = valid ? nearPayday(payday, known.today) : null
  const isToday = valid && isPayday(payday, known.today)
  const next = valid ? formatDateID(nextPayday(payday, known.today).toISOString()) : ''
  return (
    <YStack gap="$5">
      {draft.noPayday ? null : (
        <Field id="payday" label="Tanggal gajian setiap bulan (1 sampai 31)" hint="Kalau bulan itu tidak punya tanggal ini, dipakai hari terakhirnya.">
          <TextField id="payday" keyboardType="number-pad" maxLength={2} value={draft.paydayText} onChangeText={(text) => change({ paydayText: text.replace(/\D/g, '') })} />
        </Field>
      )}
      <Ticks
        options={[{ value: 'none', label: 'Tidak ada tanggal tetap' }]}
        selected={draft.noPayday ? ['none'] : []}
        onToggle={() => change({ noPayday: !draft.noPayday })}
      />
      {draft.noPayday ? <Meta>Rencananya dibuat per bulan, mulai tanggal 1.</Meta> : null}
      <Choices
        id="varies"
        label="Pemasukanmu"
        options={[
          { value: 'no', label: 'Kurang lebih tetap' },
          { value: 'yes', label: 'Berubah-ubah' },
        ]}
        value={draft.varies}
        onChange={(varies) => change({ varies })}
      />
      {near ? (
        <Choices
          id="received"
          label={isToday ? 'Uang hari ini sudah masuk?' : `Uang untuk gajian ${formatDateID(near.toISOString())} sudah masuk?`}
          options={[
            { value: 'yes', label: 'Sudah' },
            { value: 'no', label: 'Belum' },
          ]}
          value={draft.received}
          onChange={(received) => change({ received })}
        />
      ) : null}
      {valid && (!near || draft.received === 'no') ? (
        <>
          <Choices
            id="income-on"
            label="Uang berikutnya masuk"
            options={[
              { value: 'payday', label: isToday ? 'Hari ini' : next },
              { value: 'other', label: 'Tanggal lain' },
            ]}
            value={draft.incomeOn}
            onChange={(incomeOn) => change({ incomeOn })}
          />
          {draft.incomeOn === 'other' ? (
            <DateField id="income-date" label="Masuk tanggal" hint="Untuk kali ini saja, misalnya mundur karena libur." value={draft.incomeOnText} onChange={(incomeOnText) => change({ incomeOnText })} />
          ) : null}
        </>
      ) : null}
    </YStack>
  )
}

export function IncomeStep({ draft, change }: StepProps) {
  return (
    <YStack gap="$5">
      {draft.incomeUnsure ? null : (
        <Field
          id="income"
          label={draft.varies === 'yes' ? 'Pemasukan di bulan yang paling sepi (Rp)' : 'Pemasukan setiap bulan (Rp)'}
          hint={draft.varies === 'yes' ? 'Setelah dikurangi biaya kerja, misalnya bensin dan potongan aplikasi.' : 'Yang benar-benar kamu terima.'}
        >
          <RupiahInput id="income" value={draft.income} onChangeValue={(income) => change({ income })} />
        </Field>
      )}
      <Ticks options={[{ value: 'unsure', label: 'Belum yakin' }]} selected={draft.incomeUnsure ? ['unsure'] : []} onToggle={() => change({ incomeUnsure: !draft.incomeUnsure })} />
      {draft.incomeUnsure ? <Body>Tanpa jumlah ini, anggarannya belum bisa dihitung. Jawaban lain tetap bisa disimpan.</Body> : null}
      <Meta>Jangan masukkan uang yang belum pasti, misalnya THR, bonus, atau nafkah.</Meta>
    </YStack>
  )
}

export function MoneyStep({ draft, change, known }: StepProps) {
  const { balancesById } = useAccountBalances(known.accounts.map((account) => account.id))
  const update = (id: string, patch: Partial<AccountRow>) => change({ accounts: replaceRow(draft.accounts, id, patch) })
  return (
    <YStack gap="$5">
      {known.accounts.length > 0 ? (
        <YStack>
          <Body fontWeight="600" marginBottom="$2">
            Sudah tercatat
          </Body>
          {known.accounts.map((account) => {
            const balance = balancesById.get(account.id)
            return (
              <LedgerRow key={account.id}>
                <Body flex={1}>{account.name}</Body>
                {balance === undefined ? <Meta>Memuat...</Meta> : <Amount>{formatRupiah(balance)}</Amount>}
              </LedgerRow>
            )
          })}
        </YStack>
      ) : null}
      {draft.accounts.map((account) => (
        <Entry key={account.id} title={account.name.trim() || 'Akun baru'} onRemove={() => change({ accounts: draft.accounts.filter((other) => other.id !== account.id) })}>
          <Choices
            id={`${account.id}-type`}
            label="Jenis"
            options={ACCOUNT_TYPES.map((type) => ({ value: type, label: accountTypeLabel(type) }))}
            value={account.type}
            onChange={(type) => update(account.id, { type, name: account.name === accountTypeLabel(account.type) ? accountTypeLabel(type) : account.name })}
          />
          <Field id={`${account.id}-name`} label="Nama">
            <TextField id={`${account.id}-name`} value={account.name} onChangeText={(name) => update(account.id, { name })} maxLength={100} placeholder="Contoh: BCA, GoPay" />
          </Field>
          <Field id={`${account.id}-balance`} label="Saldo sekarang (Rp)">
            <RupiahInput id={`${account.id}-balance`} value={account.balance} onChangeValue={(balance) => update(account.id, { balance })} />
          </Field>
          {account.balance === 0 ? (
            <Ticks
              options={[{ value: 'zero', label: 'Saldonya memang Rp0' }]}
              selected={account.zeroConfirmed ? ['zero'] : []}
              onToggle={() => update(account.id, { zeroConfirmed: !account.zeroConfirmed })}
            />
          ) : null}
          <Choices id={`${account.id}-spendable`} label="Dipakai untuk belanja sehari-hari?" options={YES_NO} value={account.spendable} onChange={(spendable) => update(account.id, { spendable })} />
        </Entry>
      ))}
      <Add
        label={draft.accounts.length + known.accounts.length === 0 ? 'Tambah tempat uangmu' : 'Tambah akun lain'}
        onPress={() => change({ accounts: [...draft.accounts, { id: newId(), name: accountTypeLabel('cash'), type: 'cash', balance: 0, zeroConfirmed: false }] })}
      />
    </YStack>
  )
}

export function CostsStep({ draft, change, known, bills }: StepProps & { bills: components['schemas']['Bill'][] }) {
  const update = (id: string, patch: Partial<CostRow>) => change({ costs: replaceRow(draft.costs, id, patch) })
  const accounts = payers(draft, known)
  const presets = new Set(COST_PRESETS.map((preset) => preset.name))
  return (
    <YStack gap="$5">
      {bills.length > 0 ? (
        <YStack>
          <Body fontWeight="600" marginBottom="$2">
            Tagihan yang sudah tercatat
          </Body>
          {bills.map((bill) => (
            <LedgerRow key={bill.id}>
              <Body flex={1}>{`${bill.name}, tanggal ${bill.due_day}`}</Body>
              <Amount>{formatRupiah(bill.amount)}</Amount>
            </LedgerRow>
          ))}
          <Meta paddingTop="$2">Sudah ikut dihitung. Jangan dimasukkan lagi.</Meta>
        </YStack>
      ) : null}
      <Meta>Belum tahu jumlahnya? Biarkan kosong. Kamu akan diberi tahu bahwa rencananya belum lengkap.</Meta>
      {draft.costs.map((cost) => (
        <Entry key={cost.id} title={cost.name.trim() || 'Biaya baru'} onRemove={() => change({ costs: draft.costs.filter((other) => other.id !== cost.id) })}>
          {presets.has(cost.name) && cost.categoryId ? null : <CustomCost cost={cost} update={(patch) => update(cost.id, patch)} />}
          <Field id={`${cost.id}-amount`} label="Jumlah setiap bulan (Rp)">
            <RupiahInput id={`${cost.id}-amount`} value={cost.amount} onChangeValue={(amount) => update(cost.id, { amount })} />
          </Field>
          <SameBill cost={cost} bills={bills} />
          <Choices
            id={`${cost.id}-fixed`}
            label="Dibayar di tanggal tertentu setiap bulan?"
            options={YES_NO}
            value={cost.fixed ? 'yes' : 'no'}
            onChange={(answer) => update(cost.id, { fixed: answer === 'yes' })}
          />
          {cost.fixed && cost.amount > 0 ? (
            <>
              <DueDateFields id={cost.id} value={cost.due} onChange={(due) => update(cost.id, { due })} />
              {accounts.length > 1 ? (
                <Choices
                  id={`${cost.id}-account`}
                  label="Dibayar dari akun"
                  options={accounts.map((account) => ({ value: account.id, label: account.name }))}
                  value={cost.accountId}
                  onChange={(accountId) => update(cost.id, { accountId })}
                />
              ) : null}
              {cost.categoryId === INSTALMENT_CATEGORY ? <Meta>Setelah cicilan terakhir, hentikan tagihannya di Lainnya, Tagihan berulang.</Meta> : null}
            </>
          ) : null}
        </Entry>
      ))}
      <Add label="Tambah biaya lain" onPress={() => change({ costs: [...draft.costs, { id: newId(), name: '', amount: 0, fixed: false, due: { dayText: '' } }] })} />
    </YStack>
  )
}

function SameBill({ cost, bills }: { cost: CostRow; bills: components['schemas']['Bill'][] }) {
  const bill = similarBill(cost, bills)
  if (!bill) return null
  return (
    <ErrorBanner>
      {`Mirip dengan tagihan ${bill.name} yang sudah tercatat: ${formatRupiah(bill.amount)}, tanggal ${bill.due_day}. Kalau sama, hapus yang ini supaya tidak dihitung dua kali.`}
    </ErrorBanner>
  )
}

function CustomCost({ cost, update }: { cost: CostRow; update: (patch: Partial<CostRow>) => void }) {
  const categories = useCategories('expense')
  return (
    <>
      <Field id={`${cost.id}-name`} label="Nama biaya">
        <TextField id={`${cost.id}-name`} value={cost.name} onChangeText={(name) => update({ name })} maxLength={100} />
      </Field>
      {categories.data ? (
        <Choices
          id={`${cost.id}-category`}
          label="Kategori"
          options={categories.data.map((category) => ({ value: category.id, label: category.name }))}
          value={cost.categoryId}
          onChange={(categoryId) => update({ categoryId })}
        />
      ) : (
        <InlineAction hitSlop={14} onPress={() => void categories.refetch()}>
          {categories.isError ? 'Kategori belum bisa dimuat. Coba lagi' : 'Memuat kategori...'}
        </InlineAction>
      )}
    </>
  )
}

const LARGE_EXAMPLES = ['Masuk sekolah', 'Mudik', 'Pajak kendaraan', 'Servis kendaraan']

export function LargeCostsStep({ draft, change, known }: StepProps) {
  const before = openCosts(draft, known)
  const update = (id: string, patch: Partial<LargeRow>) => change({ large: replaceRow(draft.large, id, patch) })
  const add = (name: string) => change({ large: [...draft.large, { id: newId(), name, amount: 0, dateText: '' }] })
  const left = LARGE_EXAMPLES.filter((name) => !draft.large.some((cost) => cost.name === name))
  return (
    <YStack gap="$5">
      {before.length > 0 ? (
        <YStack gap="$2">
          <Body fontWeight="600">Sudah tercatat, tetapi belum disisihkan</Body>
          <Ticks
            options={before.map((goal) => ({
              value: goal.id,
              label: `${goal.name}, ${formatRupiah(goal.target_amount)}, ${formatDateID(fromDateOnly(goal.target_date!).toISOString())}`,
            }))}
            selected={draft.largeGoalIds}
            onToggle={(id) => change({ largeGoalIds: draft.largeGoalIds.includes(id) ? draft.largeGoalIds.filter((other) => other !== id) : [...draft.largeGoalIds, id] })}
          />
          <Meta>Pilih yang mau dicicil setiap gajian. Yang tidak dipilih tidak masuk rencana.</Meta>
        </YStack>
      ) : null}
      {draft.large.map((cost) => (
        <Entry key={cost.id} title={cost.name.trim() || 'Biaya baru'} onRemove={() => change({ large: draft.large.filter((other) => other.id !== cost.id) })}>
          <Field id={`${cost.id}-name`} label="Untuk apa?">
            <TextField id={`${cost.id}-name`} value={cost.name} onChangeText={(name) => update(cost.id, { name })} maxLength={100} />
          </Field>
          <Field id={`${cost.id}-amount`} label="Jumlah yang masih kurang (Rp)">
            <RupiahInput id={`${cost.id}-amount`} value={cost.amount} onChangeValue={(amount) => update(cost.id, { amount })} />
          </Field>
          <DateField id={`${cost.id}-date`} label="Dibayar paling lambat" value={cost.dateText} onChange={(dateText) => update(cost.id, { dateText })} />
        </Entry>
      ))}
      <YStack gap="$2">
        <Body fontWeight="600">{draft.large.length > 0 ? 'Tambah lagi' : 'Pilih yang ada, atau lanjut kalau tidak ada'}</Body>
        <XStack gap="$2" flexWrap="wrap">
          {[...left, 'Lainnya'].map((name) => (
            <Chip key={name} hitSlop={4} accessibilityRole="button" onPress={() => add(name === 'Lainnya' ? '' : name)}>
              <ChipLabel>{name}</ChipLabel>
            </Chip>
          ))}
        </XStack>
      </YStack>
    </YStack>
  )
}
