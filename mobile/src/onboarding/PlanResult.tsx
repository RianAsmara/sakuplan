import { useState, type ReactNode } from 'react'
import { XStack, YStack } from 'tamagui'
import { budgetPeriodLabel } from '../budgets/budgetPeriodRange'
import { ErrorBanner } from '../components/ErrorBanner'
import {
  Amount,
  Body,
  BodyS,
  ButtonLabel,
  FieldLabel,
  InlineAction,
  Meta,
  MetaS,
  PrimaryButton,
  SecondaryButton,
  SectionHeading,
} from '../components/primitives'
import { RupiahInput } from '../components/RupiahInput'
import { ErrorState, SkeletonRows } from '../components/states'
import { UnclearOutcome } from '../components/UnclearOutcome'
import { formatDateID, fromDateOnly } from '../format/date'
import { formatRupiah } from '../format/money'
import { unsureCosts, type Answers, type Draft } from './draft'
import { useApplyOnboarding, useOnboardingPreview, type PlanPart, type Preview } from './useOnboarding'

const day = (dateOnly: string) => formatDateID(fromDateOnly(dateOnly).toISOString())
const FROM_ANSWER = 'Dari jawabanmu'
const ESTIMATE = 'Perkiraan'

const MISSING: Record<Preview['missing'][number], { label: string; step: number }> = {
  income: { label: 'pemasukan', step: 3 },
  accounts: { label: 'saldo', step: 4 },
  bills: { label: 'tagihan', step: 5 },
  living: { label: 'belanja pokok', step: 5 },
}

/** The plan for the answers, and the only place that stores anything. */
export function PlanResult({
  draft,
  answers,
  change,
  onEdit,
  onDone,
  onLeave,
}: {
  draft: Draft
  answers: Answers
  change: (patch: Partial<Draft>) => void
  onEdit: (step: number) => void
  onDone: () => void
  /** Leaves while it is unclear whether the plan was saved. */
  onLeave: () => void
}) {
  const preview = useOnboardingPreview(answers)
  const apply = useApplyOnboarding()
  const plan = preview.data

  if (apply.unclear) {
    return (
      <UnclearOutcome onRetry={() => apply.retry({ onSuccess: onDone })} retrying={apply.isPending} onLeave={onLeave} leaveLabel="Buka Beranda">
        Belum ada jawaban dari server, jadi belum pasti rencanamu tersimpan. Coba lagi dari sini: tidak akan tersimpan dua kali.
      </UnclearOutcome>
    )
  }
  if (!plan) {
    if (!preview.isError) return <SkeletonRows rows={6} />
    return preview.error.outcomeUnknown ? (
      <ErrorState what="rencanamu" onRetry={() => void preview.refetch()} retrying={preview.isFetching} />
    ) : (
      <YStack gap="$4">
        <ErrorBanner>
          {preview.error.status === 409
            ? 'Ada nama akun atau target yang sudah dipakai, atau rencana pertamamu sudah pernah disimpan.'
            : 'Ada jawaban yang belum bisa dihitung. Periksa lagi jumlah dan tanggalnya.'}
        </ErrorBanner>
        <SecondaryButton onPress={() => onEdit(0)}>
          <ButtonLabel color="$terjagaTua">Periksa jawaban</ButtonLabel>
        </SecondaryButton>
      </YStack>
    )
  }

  const busy = apply.isPending || preview.isFetching
  const { full, first } = plan
  const SaveButton = full ? PrimaryButton : SecondaryButton
  const save = () => {
    if (!busy) apply.mutate({ answers, previewId: plan.preview_id }, { onSuccess: onDone })
  }

  return (
    <YStack gap="$7">
      {full ? <Headline plan={plan} full={full} /> : <Incomplete plan={plan} draft={draft} onEdit={onEdit} />}
      <Warnings plan={plan} />
      {plan.leftover > 0 ? <Leftover plan={plan} used={draft.useLeftover} onUse={(useLeftover) => change({ useLeftover })} /> : null}
      {first ? (
        <Period title="Sebelum gajian" part={first} note="Hanya dari uang yang ada di tangan sekarang.">
          <Line label="Uang di tangan" amount={first.income} source={FROM_ANSWER} />
          <SharedLines part={first} />
        </Period>
      ) : null}
      {full ? (
        <Period title={first ? 'Setelah gajian' : 'Mulai hari ini'} part={full} onEdit={() => onEdit(5)}>
          <Line label="Pemasukan" amount={full.income} source={FROM_ANSWER} />
          {full.carried_shortfall > 0 ? <Line label="Kekurangan sebelum gajian" amount={-full.carried_shortfall} source={ESTIMATE} /> : null}
          <SharedLines part={full} />
        </Period>
      ) : null}
      {full && plan.extra_money > 0 ? (
        <Body>{`Di luar itu ada ${formatRupiah(plan.extra_money)} yang sudah kamu punya. Uang ini tidak datang lagi bulan depan, jadi tidak dimasukkan ke rencana.`}</Body>
      ) : null}
      {full && plan.most_reserve > 0 ? <Adjust key={plan.preview_id} plan={plan} full={full} draft={draft} change={change} /> : null}
      {full ? <AboutHome plan={plan} full={full} first={first ?? null} /> : null}
      {full ? <Formula plan={plan} first={first ?? null} /> : null}

      <YStack gap="$3">
        {plan.replaces.length > 0 ? (
          <Body>{`Anggaranmu untuk ${plan.replaces.map((old) => budgetPeriodLabel({ start_date: old.start, end_date: old.end })).join(' dan ')} akan ditutup dan diganti rencana ini. Transaksinya tetap ada.`}</Body>
        ) : null}
        {plan.needs_acknowledgement ? <Body fontWeight="600">Uangnya belum cukup. Rencana ini tetap bisa disimpan supaya kekurangannya terlihat.</Body> : null}
        {apply.isError ? (
          <ErrorBanner>
            {apply.error.status === 409
              ? 'Ada angka yang baru berubah, jadi rencananya dihitung ulang. Periksa lagi, lalu simpan.'
              : 'Rencana belum tersimpan. Coba lagi.'}
          </ErrorBanner>
        ) : null}
        {full ? null : (
          <>
            <Body fontWeight="600">Kalau disimpan sekarang, anggarannya belum dibuat dan target belum disisihkan.</Body>
            <Body>Akun, tagihan, dan target yang sudah kamu isi tetap tersimpan. Pemasukan dan belanja pokok tidak, jadi nanti diisi lagi. Lanjutkan kapan saja di Lainnya, Lengkapi rencana pertama.</Body>
          </>
        )}
        <SaveButton disabled={busy} opacity={busy ? 0.5 : 1} accessibilityState={{ disabled: busy }} onPress={save}>
          <ButtonLabel color={full ? '$putih' : '$terjagaTua'}>
            {apply.isPending ? 'Menyimpan...' : !full ? 'Simpan dulu, belum ada anggaran' : plan.needs_acknowledgement ? 'Saya paham, simpan' : 'Simpan dan pakai rencana ini'}
          </ButtonLabel>
        </SaveButton>
        {full ? <Meta>Yang disimpan: akun, tagihan, target, tanggal gajian, dan anggaran. Semuanya bisa diubah nanti.</Meta> : null}
      </YStack>
    </YStack>
  )
}

function Headline({ plan, full }: { plan: Preview; full: PlanPart }) {
  if (full.shortfall > 0) {
    return (
      <YStack gap="$1">
        <Body>Kurang untuk kebutuhan</Body>
        <Amount size="xl" color="$peringatan">
          {formatRupiah(full.shortfall)}
        </Amount>
        <Meta>{`${day(full.start)} sampai ${day(full.end)}, sebelum menabung.`}</Meta>
      </YStack>
    )
  }
  return (
    <YStack gap="$1">
      <Body>Paling banyak bisa ditabung</Body>
      <Amount size="xl">{formatRupiah(plan.most_savings)}</Amount>
      <Meta>{`${day(full.start)} sampai ${day(full.end)}, setelah tagihan, belanja pokok, dan cadangan.`}</Meta>
    </YStack>
  )
}

function Incomplete({ plan, draft, onEdit }: { plan: Preview; draft: Draft; onEdit: (step: number) => void }) {
  const missing = plan.missing.map((key) => MISSING[key])
  const unsure = unsureCosts(draft)
  return (
    <YStack gap="$3">
      <SectionHeading>Belum lengkap</SectionHeading>
      <Body>
        {`Belum diisi: ${missing.map(({ label }) => label).join(', ')}.${unsure.length > 0 ? ` Masih kosong: ${unsure.join(', ')}.` : ''} Karena itu sisa uangmu belum bisa dihitung.`}
      </Body>
      <PrimaryButton onPress={() => onEdit(missing[0].step)}>
        <ButtonLabel color="$putih">Lengkapi sekarang</ButtonLabel>
      </PrimaryButton>
    </YStack>
  )
}

function Warnings({ plan }: { plan: Preview }) {
  const has = (warning: Preview['warnings'][number]) => plan.warnings.includes(warning)
  const { first, full } = plan
  const postponed = full?.costs.filter((cost) => cost.postponed) ?? []
  const short = has('SHORTFALL') || has('SHORTFALL_BEFORE_PAYDAY')
  const heavy = has('INSTALMENTS_VERY_HIGH')
  if (plan.warnings.length === 0) return null
  return (
    <YStack gap="$3">
      {first && first.shortfall > 0 && !has('SHORTFALL_BEFORE_PAYDAY') ? (
        <Body>{`Uang di tanganmu kurang ${formatRupiah(first.shortfall)} sampai ${day(first.end)}. Penghasilanmu sampai hari itu belum dihitung, jadi kekurangan ini tidak dibawa ke periode berikutnya.`}</Body>
      ) : null}
      {first && has('SHORTFALL_BEFORE_PAYDAY') ? (
        <ErrorBanner>{`Sebelum gajian kurang ${formatRupiah(first.shortfall)}. Kekurangan ini ikut dihitung dari pemasukan berikutnya.`}</ErrorBanner>
      ) : null}
      {has('EXISTING_GOALS_DO_NOT_FIT') ? (
        <ErrorBanner>Uangnya belum cukup untuk target tabungan yang sudah kamu punya. Kamu bisa mengarsipkan target di Lainnya, Target tabungan.</ErrorBanner>
      ) : null}
      {postponed.map((cost) => (
        <Body key={cost.name}>{`Belum bisa menyisihkan ${formatRupiah(cost.amount)} untuk ${cost.name}, jatuh tempo ${day(cost.due)}.`}</Body>
      ))}
      {has('SAVINGS_LOWERED') ? <Body>{`Tabungan diturunkan ke ${formatRupiah(full?.savings ?? 0)}, paling banyak yang muat.`}</Body> : null}
      {has('FUTURE_INCOME_NOT_COUNTED') ? <Body>Belum termasuk uang yang akan masuk sebelum tanggal itu.</Body> : null}
      {has('SALARY_ALREADY_IN') && full ? (
        <Body>{`Pemasukan ini harus cukup sampai ${day(full.end)}. Beranda juga menghitung sampai gajian sesudah itu.`}</Body>
      ) : null}
      {has('INSTALMENTS_HIGH') || heavy ? (
        <Body>
          {`Cicilanmu ${formatRupiah(plan.instalments)} sebulan, ${heavy ? '40% atau lebih' : 'lebih dari 30%'} dari pemasukan. ${heavy ? 'Ini beban berat.' : ''} Sebaiknya jangan menambah utang dulu. Batas 30% dan 40% ini patokan untuk pemberi pinjaman, bukan aturan untukmu.`}
        </Body>
      ) : null}
      {short || heavy ? (
        <YStack gap="$2">
          <BodyS fontWeight="600">Kalau uangnya tidak cukup</BodyS>
          <BodyS>
            Dahulukan makan, tempat tinggal, listrik dan air, ongkos kerja, kesehatan, dan sekolah. Setelah itu cicilan rumah atau kendaraan kerja, lalu pembayaran minimum utang lain. Urutan ini saran kami, bukan aturan. Kiriman untuk orang tua kamu yang putuskan.
          </BodyS>
          <BodyS>Sulit membayar cicilan? Hubungi pemberi pinjaman lebih awal untuk meminta keringanan. Kontak OJK di 157 bisa membantu. Bantuan pemerintah bisa dicek di cekbansos.kemensos.go.id.</BodyS>
        </YStack>
      ) : null}
    </YStack>
  )
}

/** Money left before the payday, for costs the next salary cannot cover. The user decides. */
function Leftover({ plan, used, onUse }: { plan: Preview; used: boolean; onUse: (use: boolean) => void }) {
  // Costs due after the first period; the ones before it are paid in full anyway.
  const costs = (used ? plan.first?.costs : plan.full?.costs) ?? []
  const names = costs.filter((cost) => cost.due > (plan.first?.end ?? '')).map((cost) => cost.name)
  return (
    <YStack gap="$3">
      <SectionHeading>Sisa uang sebelum gajian</SectionHeading>
      <Body>
        {used
          ? `${formatRupiah(plan.leftover)} disisihkan untuk ${names.join(', ')}. Setelah rencana disimpan, setor uang itu ke targetnya di Lainnya, Target tabungan, sebelum gajian. Kalau tidak, uangnya terhitung bebas lagi setelah gajian.`
          : `Ada ${formatRupiah(plan.leftover)} yang belum dipakai sebelum gajian. Uang ini bisa disisihkan untuk ${names.join(', ')}.`}
      </Body>
      <SecondaryButton onPress={() => onUse(!used)}>
        <ButtonLabel color="$terjagaTua">{used ? 'Batal sisihkan' : `Sisihkan ${formatRupiah(plan.leftover)}`}</ButtonLabel>
      </SecondaryButton>
    </YStack>
  )
}

function Period({ title, part, note, onEdit, children }: { title: string; part: PlanPart; note?: string; onEdit?: () => void; children: ReactNode }) {
  return (
    <YStack>
      <XStack justifyContent="space-between" alignItems="center" gap="$3">
        <SectionHeading flex={1}>{title}</SectionHeading>
        {onEdit ? (
          <InlineAction hitSlop={14} accessibilityRole="button" onPress={onEdit}>
            Ubah biaya
          </InlineAction>
        ) : null}
      </XStack>
      <Meta paddingBottom="$3">{`${part.start === part.end ? day(part.start) : `${day(part.start)} sampai ${day(part.end)}`}.${note ? ` ${note}` : ''}`}</Meta>
      {children}
    </YStack>
  )
}

/** What both periods can contain. Zero lines are left out, except the last. */
function SharedLines({ part }: { part: PlanPart }) {
  return (
    <>
      {part.bill_lines.map((line, index) => (
        <Line key={`b${index}`} label={line.name} amount={-line.amount} source={`Tagihan. ${FROM_ANSWER}`} />
      ))}
      {part.living_lines.map((line, index) => (
        <Line key={`l${index}`} label={line.name} amount={-line.amount} source={line.source === 'answer' ? FROM_ANSWER : `${ESTIMATE}, dibagi menurut jumlah hari`} />
      ))}
      {part.costs
        .filter((cost) => !cost.postponed)
        .map((cost) => (
          <Line
            key={cost.name}
            label={cost.name}
            amount={-cost.amount}
            source={cost.amount === cost.needed ? FROM_ANSWER : `${ESTIMATE}, dicicil dari ${formatRupiah(cost.needed)} sampai ${day(cost.due)}`}
          />
        ))}
      {part.existing_goals > 0 ? <Line label="Target yang sudah ada" amount={-part.existing_goals} source="Dari catatanmu" /> : null}
      {part.reserve > 0 ? <Line label="Cadangan" amount={-part.reserve} source={`${ESTIMATE}, untuk hal tak terduga`} /> : null}
      {part.savings > 0 ? <Line label="Ditabung" amount={-part.savings} source={FROM_ANSWER} /> : null}
      {part.shortfall > 0 ? <Line label="Kurang" amount={-part.shortfall} strong /> : <Line label="Belum dialokasikan" amount={part.unallocated} strong />}
    </>
  )
}

function Line({ label, amount, source, strong }: { label: string; amount: number; source?: string; strong?: boolean }) {
  return (
    <XStack justifyContent="space-between" alignItems="center" gap="$3" paddingVertical={12} borderTopWidth={1} borderTopColor="$hairline">
      <YStack flex={1}>
        <Body fontWeight={strong ? '700' : '400'}>{label}</Body>
        {source ? <MetaS>{source}</MetaS> : null}
      </YStack>
      <Amount color={strong && amount < 0 ? '$peringatan' : '$tinta'}>{formatRupiah(amount)}</Amount>
    </XStack>
  )
}

/** The two amounts that are the user's to choose. Nothing is saved for them by default. */
function Adjust({ plan, full, draft, change }: { plan: Preview; full: PlanPart; draft: Draft; change: (patch: Partial<Draft>) => void }) {
  const [savings, setSavings] = useState(full.savings)
  const [reserve, setReserve] = useState(full.reserve)
  const goal = plan.saving_goal
  const changed = savings !== full.savings || reserve !== full.reserve
  return (
    <YStack gap="$4">
      <SectionHeading>Atur sendiri</SectionHeading>
      {goal ? (
        <YStack gap="$1">
          <FieldLabel htmlFor="plan-savings">{`Ditabung untuk ${goal.name} setiap gajian (Rp)`}</FieldLabel>
          <RupiahInput id="plan-savings" accessibilityLabel={`Ditabung untuk ${goal.name} setiap gajian (Rp)`} value={savings} onChangeValue={setSavings} />
          <Meta>
            {`Paling banyak ${formatRupiah(plan.most_savings)}. Targetnya ${formatRupiah(goal.target_amount)}${goal.source === 'estimate' ? ' (perkiraan: tagihan dan belanja pokok satu bulan)' : ''}.${goal.per_cycle > 0 ? ` Supaya tercapai tepat waktu perlu ${formatRupiah(goal.per_cycle)} setiap gajian.` : ''}`}
          </Meta>
        </YStack>
      ) : (
        <Body>Mau menabung juga? Buat targetnya nanti di Lainnya, Target tabungan.</Body>
      )}
      <YStack gap="$1">
        <FieldLabel htmlFor="plan-reserve">Cadangan (Rp)</FieldLabel>
        <RupiahInput id="plan-reserve" accessibilityLabel="Cadangan (Rp)" value={reserve} onChangeValue={setReserve} />
        <Meta>{`Tidak dihitung sebagai uang belanja. Bisa dilepas kalau ada hal mendadak. Paling banyak ${formatRupiah(plan.most_reserve)}.${plan.least_reserve > 0 ? ` Paling sedikit ${formatRupiah(plan.least_reserve)}, batas aman minimum di profilmu.` : ''}`}</Meta>
      </YStack>
      {changed ? (
        <SecondaryButton onPress={() => change({ savings: goal ? Math.min(savings, goal.target_amount) : 0, reserve: reserve === full.reserve ? draft.reserve : reserve })}>
          <ButtonLabel color="$terjagaTua">Hitung ulang</ButtonLabel>
        </SecondaryButton>
      ) : null}
    </YStack>
  )
}

function AboutHome({ plan, full, first }: { plan: Preview; full: PlanPart; first: PlanPart | null }) {
  const living = (first ?? full).living
  return (
    <YStack gap="$2">
      <SectionHeading>Kenapa Beranda bisa berbeda</SectionHeading>
      <Body>
        {`Angka aman belanja di Beranda masih berisi ${formatRupiah(living)} untuk belanja pokok, karena uang itu memang untuk dibelanjakan.${plan.bills_on_payday > 0 ? ` Beranda juga sudah menyisihkan ${formatRupiah(plan.bills_on_payday)} untuk tagihan yang jatuh tempo tepat di hari gajian.` : ''}`}
      </Body>
    </YStack>
  )
}

function Formula({ plan, first }: { plan: Preview; first: PlanPart | null }) {
  const [open, setOpen] = useState(false)
  return (
    <YStack gap="$2">
      <InlineAction hitSlop={14} accessibilityRole="button" accessibilityState={{ expanded: open }} onPress={() => setOpen(!open)}>
        {open ? 'Tutup cara menghitung' : 'Lihat cara menghitung'}
      </InlineAction>
      {open ? (
        <YStack gap="$2">
          <BodyS>Paling banyak bisa ditabung = pemasukan, dikurangi tagihan, belanja pokok, cadangan, target yang sudah ada, dan cicilan biaya besar.</BodyS>
          <BodyS>Cadangan = 5% dari pemasukan, atau batas aman minimum di profilmu kalau lebih besar, selama uangnya ada.</BodyS>
          <BodyS>Biaya besar dibagi rata ke setiap gajian sampai tanggalnya. Yang jatuh tempo di periode ini disisihkan penuh. Kalau tidak muat, yang tanggalnya paling jauh ditunda lebih dulu.</BodyS>
          {first ? <BodyS>Sebelum gajian, belanja pokok dihitung per hari dan dibulatkan ke atas.</BodyS> : null}
          {plan.missing.length === 0 ? <BodyS>Tagihan bulanan dihitung paling sedikit satu kali di setiap periode gajian.</BodyS> : null}
        </YStack>
      ) : null}
      <Meta>Ini simulasi dari angka yang kamu isi, bukan nasihat keuangan.</Meta>
    </YStack>
  )
}

