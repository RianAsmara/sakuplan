import { GoogleOneTapSignIn, type OneTapSuccessData } from 'react-native-nitro-google-signin'
import { api } from '../api/client'
import type { components } from '../api/client'
import { ApiError, errorBody, statusFromError } from '../api/errors'

export interface GoogleAccount {
  idToken: string
  email: string
}

/** Lets the user choose a Google account. Null when they changed their mind. */
export async function chooseGoogleAccount(): Promise<GoogleAccount | null> {
  let challenge: components['schemas']['GoogleChallenge']
  try {
    challenge = (await api.post<components['schemas']['GoogleChallenge']>('/v1/auth/google/challenge')).data
  } catch (error) {
    throw new ApiError('google_challenge_failed', statusFromError(error), errorBody(error))
  }
  let data: OneTapSuccessData | null
  try {
    GoogleOneTapSignIn.configure({ webClientId: challenge.client_id, nonce: challenge.nonce })
    await GoogleOneTapSignIn.checkPlayServices()
    data = (await GoogleOneTapSignIn.presentExplicitSignIn()).data
  } catch {
    // The native message can name the account, so it goes nowhere.
    throw new ApiError('google_sheet_failed', 400, { code: 'GOOGLE_SHEET_FAILED' })
  }
  // SakuPlan has a session of its own; the library must not keep the token.
  await GoogleOneTapSignIn.signOut().catch(() => undefined)
  return data && { idToken: data.idToken, email: data.user.email ?? '' }
}

/** What to say when a step with Google failed. */
export function googleErrorMessage(error: unknown): string {
  const { code, status } = error instanceof ApiError ? error : { code: undefined, status: 500 }
  switch (code) {
    case 'GOOGLE_SHEET_FAILED':
      return 'Login Google tidak bisa dibuka di HP ini. Perbarui Layanan Google Play, atau masuk dengan email dan kata sandi.'
    case 'GOOGLE_TOKEN_INVALID':
      return 'Waktunya habis. Pilih akun Googlemu lagi.'
    case 'GOOGLE_OTHER_ACCOUNT':
      return 'Akun SakuPlan dengan email ini memakai akun Google lain. Masuk dengan akun Google itu, atau dengan kata sandi.'
    case 'GOOGLE_UNAVAILABLE':
      return 'Login Google sedang tidak tersedia. Coba lagi nanti, atau masuk dengan email dan kata sandi.'
  }
  if (status === 429) return 'Terlalu banyak percobaan. Tunggu beberapa menit, lalu coba lagi.'
  if (status === 401) return 'Kata sandi salah.'
  if (status === 403) return 'Akun ini tidak bisa dipakai untuk masuk.'
  if (status === 409) return 'Belum berhasil. Coba lagi dari awal.'
  return 'Tidak bisa terhubung ke server. Periksa koneksimu, lalu coba lagi.'
}
