import { useQuery } from '@tanstack/react-query'
import { queryKeys } from '@/api/query-keys'
import { listRooms } from '@/api/rooms'

export function useActiveRooms() {
  return useQuery({ queryKey: queryKeys.activeRooms, queryFn: ({ signal }) => listRooms({ aktif: true }, signal) })
}