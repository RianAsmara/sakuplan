import { fireEvent, screen } from '@testing-library/react-native'
import { AxiosError } from 'axios'
import LoginScreen from '../../app/(auth)/login'
import { api } from '../api/client'
import { StartOver } from '../profile/StartOver'
import { renderScreen, settle, texts } from '../testing/renderScreen'
import { saveRefreshToken } from './secureTokens'
import { useAuthStore } from './store'

const mockGoogle = { configure: jest.fn(), checkPlayServices: jest.fn(), presentExplicitSignIn: jest.fn(), signOut: jest.fn() }
jest.mock('react-native-nitro-google-signin', () => ({
  GoogleOneTapSignIn: new Proxy({}, { get: (_, name: keyof typeof mockGoogle) => mockGoogle[name] }),
}))
jest.mock('../api/client', () => ({ api: { get: jest.fn(), post: jest.fn() } }))
jest.mock('./secureTokens', () => ({ saveRefreshToken: jest.fn() }))
jest.mock('expo-router', () => ({ useRouter: () => ({ navigate: jest.fn(), replace: jest.fn() }) }))

const post = api.post as jest.Mock
const refused = (status: number, code?: string) => new AxiosError('failed', undefined, undefined, undefined, { status, data: { error: { code } } } as never)
const pair = { access_token: 'a', refresh_token: 'r', user: { id: 'u', email: 'ani@gmail.com', has_password: false } }
const sent = () => post.mock.calls.filter(([url]) => url === '/v1/auth/google').map(([, body]) => body)
/** Answers the challenge, and then each sign-in in turn. */
function serve(...answers: unknown[]) {
  post.mockImplementation(async (url: string) => {
    if (url === '/v1/auth/google/challenge') return { data: { client_id: 'web', nonce: 'n' } }
    const next = answers.shift()
    if (next instanceof Error) throw next
    return { data: next }
  })
}
const press = async (label: string) => {
  await fireEvent.press(screen.getByText(label))
  await settle()
}

beforeEach(() => {
  jest.clearAllMocks()
  useAuthStore.setState({ accessToken: null, user: null })
  mockGoogle.checkPlayServices.mockResolvedValue(undefined)
  mockGoogle.signOut.mockResolvedValue(undefined)
  mockGoogle.presentExplicitSignIn.mockResolvedValue({ type: 'success', data: { idToken: 't', user: { email: 'ani@gmail.com' } } })
})

it('signs in a known Google account at once', async () => {
  serve(pair)
  const client = await renderScreen(<LoginScreen />)
  await press('Lanjutkan dengan Google')
  expect(mockGoogle.configure).toHaveBeenCalledWith({ webClientId: 'web', nonce: 'n' })
  expect(sent()).toEqual([{ id_token: 't' }])
  expect(saveRefreshToken).toHaveBeenCalledWith('r')
  expect(useAuthStore.getState().accessToken).toBe('a')
  expect(client.getQueryData(['me'])).toEqual(pair.user)
  expect(mockGoogle.signOut).toHaveBeenCalled()
})

it('asks for the password of an existing account, and says when it is wrong', async () => {
  serve(refused(409, 'GOOGLE_LINK_REQUIRED'), refused(401, 'UNAUTHORIZED'), pair)
  await renderScreen(<LoginScreen />)
  await press('Lanjutkan dengan Google')
  expect(texts().join(' ')).toContain('Sudah ada akun SakuPlan untuk ani@gmail.com')
  await press('Hubungkan dan masuk')
  expect(sent()).toHaveLength(1)
  await fireEvent.changeText(screen.getByLabelText('Kata sandi SakuPlan'), 'salah')
  await press('Hubungkan dan masuk')
  expect(texts()).toContain('Kata sandi salah.')
  await fireEvent.changeText(screen.getByLabelText('Kata sandi SakuPlan'), 'benar')
  await press('Hubungkan dan masuk')
  expect(sent().slice(1)).toEqual([{ id_token: 't', password: 'salah' }, { id_token: 't', password: 'benar' }])
  expect(useAuthStore.getState().accessToken).toBe('a')
})

it('creates an account only after consent, and starts again when the token is too old', async () => {
  serve(refused(409, 'GOOGLE_CONSENT_REQUIRED'), refused(401, 'GOOGLE_TOKEN_INVALID'))
  await renderScreen(<LoginScreen />)
  await press('Lanjutkan dengan Google')
  await fireEvent.press(screen.getAllByText('Buat akun').at(-1)!)
  await settle()
  expect(sent()).toHaveLength(1)
  await fireEvent.press(screen.getByLabelText('Setujui Ketentuan Layanan dan Kebijakan Privasi'))
  await fireEvent.press(screen.getAllByText('Buat akun').at(-1)!)
  await settle()
  expect(sent()[1]).toMatchObject({ id_token: 't', accepted_terms_version: expect.any(String), accepted_privacy_version: expect.any(String) })
  expect(texts()).toContain('Waktunya habis. Pilih akun Googlemu lagi.')
  expect(texts()).toContain('Lanjutkan dengan Google')
})

it('says nothing when the user closes the sheet, and explains when it cannot open', async () => {
  serve()
  mockGoogle.presentExplicitSignIn.mockResolvedValueOnce({ type: 'cancelled', data: null })
  await renderScreen(<LoginScreen />)
  await press('Lanjutkan dengan Google')
  expect(sent()).toHaveLength(0)
  expect(screen.queryAllByRole('alert')).toHaveLength(0)
  mockGoogle.checkPlayServices.mockRejectedValueOnce(new Error('ani@gmail.com'))
  await press('Lanjutkan dengan Google')
  expect(texts().join(' ')).toContain('Login Google tidak bisa dibuka di HP ini')
  expect(texts().join(' ')).not.toContain('ani@gmail.com')
})

it('tells a wrong password from a lost connection', async () => {
  post.mockRejectedValueOnce(refused(401)).mockRejectedValueOnce(new AxiosError('offline'))
  await renderScreen(<LoginScreen />)
  const [email, password] = screen.getAllByDisplayValue('')
  await fireEvent.changeText(email!, 'a@b.c')
  await fireEvent.changeText(password!, 'x')
  await fireEvent.press(screen.getAllByText('Masuk').at(-1)!)
  await settle()
  expect(texts()).toContain('Email atau kata sandi salah.')
  await fireEvent.press(screen.getAllByText('Masuk').at(-1)!)
  await settle()
  expect(texts().join(' ')).toContain('Tidak bisa terhubung ke server')
})

it('lets a user without a password confirm with Google', async () => {
  ;(api.get as jest.Mock).mockResolvedValue({ data: pair.user })
  post.mockImplementation(async (url: string) => {
    if (url === '/v1/auth/google/challenge') return { data: { client_id: 'web', nonce: 'n' } }
    throw refused(403)
  })
  await renderScreen(<StartOver />)
  await press('Kosongkan data')
  expect(screen.queryByLabelText('Kata sandi')).toBeNull()
  await fireEvent.changeText(screen.getByLabelText('Ketik KOSONGKAN'), 'KOSONGKAN')
  await press('Konfirmasi dengan Google')
  await press('Hapus semua data')
  expect(post).toHaveBeenLastCalledWith('/v1/me/start-over', { confirmation: 'KOSONGKAN', google_id_token: 't' })
  expect(texts().join(' ')).toContain('bukan akun Google yang kamu pakai')
  // A token works once.
  expect(texts()).toContain('Konfirmasi dengan Google')
})
