import { fireEvent, screen } from '@testing-library/react-native'
import GoalsScreen from '../../app/(app)/goals'
import { api } from '../api/client'
import { answer, renderScreen, settle, texts } from '../testing/renderScreen'

jest.mock('../api/client', () => ({ api: { get: jest.fn(), post: jest.fn(), patch: jest.fn() } }))
jest.mock('expo-router', () => ({ useRouter: () => ({ push: jest.fn() }), router: {} }))
jest.mock('react-native-safe-area-context', () =>
  jest.requireActual('react-native-safe-area-context/jest/mock').default,
)

const press = async (name: string) => {
  await fireEvent.press(screen.getByText(name))
  await settle()
}
const goal = { id: 'g', name: 'Dana darurat', target_amount: 5_000_000, monthly_commitment: 500_000 }
const show = (goals: unknown[], progress: unknown[]) =>
  (api.get as jest.Mock).mockImplementation(answer({ '/v1/goals': { data: goals }, '/v1/dashboard': { goals: progress } }))

it('adds a goal with the calendar date that was typed', async () => {
  show([], [])
  ;(api.post as jest.Mock).mockResolvedValue({ data: goal })
  await renderScreen(<GoalsScreen />)
  await press('Tambah target')
  await fireEvent.changeText(screen.getByPlaceholderText(/Dana darurat/), 'Dana darurat')
  const [target, commitment] = screen.getAllByPlaceholderText('0')
  await fireEvent.changeText(target, '5000000')
  await fireEvent.changeText(commitment, '500000')
  const date = screen.getByPlaceholderText('Tanggal/bulan/tahun')
  await fireEvent.changeText(date, '01012020')
  await press('Simpan target')
  expect(api.post).not.toHaveBeenCalled()

  await fireEvent.changeText(date, '31122099')
  await press('Simpan target')
  expect(api.post).toHaveBeenCalledWith('/v1/goals', {
    name: 'Dana darurat',
    target_amount: 5_000_000,
    target_date: '2099-12-31T12:00:00Z',
    monthly_commitment: 500_000,
    priority: 0,
  })
})

it('says what happens to the money before archiving a goal', async () => {
  show([goal], [{ goal_id: 'g', contributed: 700_000, progress_percent: 14 }])
  ;(api.patch as jest.Mock).mockResolvedValue({ data: goal })
  await renderScreen(<GoalsScreen />)
  await press('Arsipkan target')
  expect(texts().join(' ')).toContain('tidak lagi disisihkan')
  expect(texts().join(' ')).toContain('Rp700.000 yang sudah disetor tetap tercatat')
  await press('Arsipkan target')
  expect(api.patch).toHaveBeenCalledWith('/v1/goals/g', { status: 'archived' })
})
