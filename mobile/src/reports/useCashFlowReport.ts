import { useQuery } from '@tanstack/react-query'
import { api } from '../api/client'
import type { components } from '../api/client'

type GroupBy = components['schemas']['CashFlowReport']['group_by']

/** `start` and `end` are inclusive YYYY-MM-DD dates; the API rejects timestamps. */
export function useCashFlowReport({
  start,
  end,
  groupBy = 'day',
}: {
  start: string
  end: string
  groupBy?: GroupBy
}) {
  return useQuery({
    queryKey: ['reports', 'cash-flow', start, end, groupBy],
    queryFn: async () => {
      try {
        const { data } = await api.get<components['schemas']['CashFlowReport']>(
          '/v1/reports/cash-flow',
          { params: { start, end, group_by: groupBy } },
        )
        return data
      } catch {
        throw new Error('failed_to_load_cash_flow_report')
      }
    },
  })
}
