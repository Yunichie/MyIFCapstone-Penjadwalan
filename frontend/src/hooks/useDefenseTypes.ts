import { useQuery } from '@tanstack/react-query'
import { listDefenseTypes } from '@/api/defense-types'
import { queryKeys } from '@/api/query-keys'

export function useDefenseTypes() {
  return useQuery({ queryKey: queryKeys.defenseTypes, queryFn: ({ signal }) => listDefenseTypes(signal) })
}