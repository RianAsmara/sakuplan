import type { components } from '../api/client'

type RiskLevel = components['schemas']['SafeToSpend']['risk_level']

/** States what the level means and does not judge: `healthy` is any daily figure above zero. */
export function riskLevelMeta(risk: RiskLevel): { label: string; color: string } {
  switch (risk) {
    case 'healthy':
      return { label: 'Masih ada sisa', color: '$kulit' }
    case 'attention':
      return { label: 'Hampir tidak ada sisa', color: '$kulit' }
    case 'high':
      return { label: 'Kurang sampai gajian', color: '$peringatan' }
  }
}
