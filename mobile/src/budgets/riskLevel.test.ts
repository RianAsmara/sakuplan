import { riskLevelMeta } from './riskLevel'

it.each([
  ['healthy', 'Masih ada sisa', '$kulit'],
  ['attention', 'Hampir tidak ada sisa', '$kulit'],
  ['high', 'Kurang sampai gajian', '$peringatan'],
] as const)('states what %s means', (risk, label, color) => {
  expect(riskLevelMeta(risk)).toEqual({ label, color })
})
