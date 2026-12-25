import { YStack } from 'tamagui'
import { Choices } from '../components/Choices'
import { Body, FieldLabel, Meta } from '../components/primitives'
import { TextField } from '../components/TextField'
import { formatDateID, fromDateOnly } from '../format/date'
import { useToday } from '../time/today'
import { dueDateOptions, firstDueDateOf, type DueAnswers } from './firstDueDate'

const dateLabel = (dateOnly: string) => formatDateID(fromDateOnly(dateOnly).toISOString())
const YES_NO: { value: 'yes' | 'no'; label: string }[] = [
  { value: 'no', label: 'Tidak' },
  { value: 'yes', label: 'Ya' },
]
const PAID: typeof YES_NO = [
  { value: 'no', label: 'Belum' },
  { value: 'yes', label: 'Sudah' },
]

/** The due day of a monthly bill, and what of it is unpaid. */
export function DueDateFields({
  id,
  value,
  onChange,
}: {
  id: string
  value: DueAnswers
  onChange: (value: DueAnswers) => void
}) {
  const today = useToday()
  const options = dueDateOptions(value, today)
  const first = firstDueDateOf(value, today)
  return (
    <YStack gap="$4">
      <YStack gap="$1">
        <FieldLabel htmlFor={`${id}-due-day`}>Tanggal jatuh tempo (1 sampai 31)</FieldLabel>
        <TextField
          id={`${id}-due-day`}
          accessibilityLabel="Tanggal jatuh tempo (1 sampai 31)"
          keyboardType="number-pad"
          maxLength={2}
          value={value.dayText}
          onChangeText={(text) => onChange({ ...value, dayText: text.replace(/\D/g, '') })}
        />
        {!options && value.dayText !== '' ? (
          <Meta color="$peringatan">Isi tanggal 1 sampai 31.</Meta>
        ) : null}
      </YStack>
      {options ? (
        <Choices
          id={`${id}-overdue`}
          label="Ada yang terlambat dan belum dibayar?"
          options={YES_NO}
          value={value.overdue}
          onChange={(overdue) => onChange({ ...value, overdue })}
        />
      ) : null}
      {options && value.overdue === 'yes' ? (
        <Choices
          id={`${id}-overdue-since`}
          label="Belum dibayar sejak jatuh tempo"
          options={options.past.map((date) => ({ value: date, label: dateLabel(date) }))}
          value={options.since}
          onChange={(since) => onChange({ ...value, since })}
        />
      ) : options && value.overdue === 'no' ? (
        <Choices
          id={`${id}-paid`}
          label={`Jatuh tempo ${dateLabel(options.next)} sudah dibayar?`}
          options={PAID}
          value={value.paid}
          onChange={(paid) => onChange({ ...value, paid })}
        />
      ) : null}
      {first ? (
        <Body>
          {value.overdue === 'yes'
            ? `Semua jatuh tempo sejak ${dateLabel(first)} ikut disisihkan sampai kamu menandainya lunas.`
            : `Disisihkan mulai jatuh tempo ${dateLabel(first)}.`}
        </Body>
      ) : null}
    </YStack>
  )
}
