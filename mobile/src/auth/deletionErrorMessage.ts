export function deletionErrorMessage(status: number): string {
  if (status === 403) return 'Kata sandi salah. Akunmu belum dihapus.'
  if (status === 429) return 'Terlalu banyak percobaan. Tunggu beberapa menit, lalu coba lagi.'
  return 'Akunmu belum dihapus. Periksa koneksimu, lalu coba lagi.'
}
