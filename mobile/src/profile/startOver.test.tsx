import { fireEvent, screen } from '@testing-library/react-native'
import { api } from '../api/client'
import { failure, renderScreen, settle, texts, touch } from '../testing/renderScreen'
import { StartOver } from './StartOver'

const mockReplace = jest.fn()
jest.mock('../api/client', () => ({ api: { get: jest.fn(), post: jest.fn() } }))
jest.mock('expo-router', () => ({ useRouter: () => ({ replace: mockReplace }) }))

const post = api.post as jest.Mock
const press = async (label: string) => {
  await fireEvent.press(screen.getByText(label))
  await settle()
}
beforeEach(() => jest.clearAllMocks())

it('erases only after the word and the password, then opens the onboarding', async () => {
  post.mockResolvedValue({ data: { id: 'u', onboarding_status: 'pending' } })
  const client = await renderScreen(<StartOver />)
  client.setQueryData(['bills'], [{ id: 'old' }])
  await touch('Kosongkan data')
  expect(texts().join(' ')).toContain('tidak bisa dibatalkan')
  await press('Hapus semua data')
  await fireEvent.changeText(screen.getByLabelText('Kata sandi'), 'rahasia-saya')
  await fireEvent.changeText(screen.getByLabelText('Ketik KOSONGKAN'), 'kosongkan')
  await press('Hapus semua data')
  expect(post).not.toHaveBeenCalled()

  await fireEvent.changeText(screen.getByLabelText('Ketik KOSONGKAN'), 'KOSONGKAN')
  await press('Hapus semua data')
  expect(post.mock.calls).toEqual([['/v1/me/start-over', { confirmation: 'KOSONGKAN', password: 'rahasia-saya' }]])
  expect(client.getQueryData(['bills'])).toBeUndefined()
  expect(mockReplace).toHaveBeenCalledWith('/(app)/onboarding')
})

it.each([
  [403, 'Kata sandi salah. Datamu belum dihapus.'],
  [undefined, 'mungkin sudah terhapus'],
])('says what happened after %s', async (status, text) => {
  post.mockRejectedValue(failure(status))
  await renderScreen(<StartOver />)
  await press('Kosongkan data')
  await fireEvent.changeText(screen.getByLabelText('Ketik KOSONGKAN'), 'KOSONGKAN')
  await fireEvent.changeText(screen.getByLabelText('Kata sandi'), 'x')
  await press('Hapus semua data')
  expect(texts().join(' ')).toContain(text)
  expect(mockReplace).not.toHaveBeenCalled()
})
