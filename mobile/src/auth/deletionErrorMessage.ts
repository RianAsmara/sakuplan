export function deletionErrorMessage(status: number, hasPassword = true): string {
  if (status === 403) return `${hasPassword ? 'Kata sandi salah.' : 'Itu bukan akun Google yang kamu pakai untuk masuk, atau waktunya habis.'} Akunmu belum dihapus.`
  if (status === 429) return 'Terlalu banyak percobaan. Tunggu beberapa menit, lalu coba lagi.'
  return 'Akunmu belum dihapus. Periksa koneksimu, lalu coba lagi.'
}
