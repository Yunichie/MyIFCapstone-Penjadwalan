import { useQuery } from '@tanstack/react-query'
import { useSearchParams } from 'react-router'
import { listDefenseTypes } from '@/api/defense-types'
import { listUnscheduledGroups } from '@/api/groups'
import { queryKeys } from '@/api/query-keys'
import { listRooms } from '@/api/rooms'
import { LoadError } from '@/components/LoadError'
import { parseJenis } from '@/lib/defense'
import { GROUP_OPTIONS_PARAMS } from './schedule-schema'
import { ScheduleForm } from './ScheduleForm'

/**
 * /jadwal/baru (M6-04, M6-05, M6-07). Loads the groups that can still be scheduled,
 * the defense type rules, and the active rooms, then shows the form.
 * The group dropdown uses the unscheduled list (no GET /kelompok/{kode} in the contract).
 */
export function NewSchedule() {
  const [searchParams, setSearchParams] = useSearchParams()
  const jenis = parseJenis(searchParams.get('jenis'))
  const kelompok = searchParams.get('kelompok') ?? ''

  const groups = useQuery({
    queryKey: queryKeys.unscheduledGroups({ jenis, ...GROUP_OPTIONS_PARAMS }),
    queryFn: ({ signal }) => listUnscheduledGroups({ jenis, ...GROUP_OPTIONS_PARAMS }, signal),
  })
  const defenseTypes = useQuery({
    queryKey: queryKeys.defenseTypes,
    queryFn: ({ signal }) => listDefenseTypes(signal),
  })
  const rooms = useQuery({
    queryKey: queryKeys.activeRooms,
    queryFn: ({ signal }) => listRooms({ aktif: true }, signal),
  })

  const queries = [groups, defenseTypes, rooms]
  const failed = queries.find((q) => q.isError)

  return (
    <section aria-labelledby="new-schedule-title" className="mx-auto max-w-2xl">
      <h1 id="new-schedule-title" className="text-2xl font-semibold">
        Jadwalkan kelompok
      </h1>
      <div className="mt-4">
        {failed ? (
          <LoadError
            error={failed.error}
            onRetry={() => queries.filter((q) => q.isError).forEach((q) => void q.refetch())}
          />
        ) : !groups.data || !defenseTypes.data || !rooms.data ? (
          <p role="status" className="text-slate-700">
            Memuat…
          </p>
        ) : (
          <ScheduleForm
            key={jenis}
            jenis={jenis}
            initialGroup={kelompok}
            groups={groups.data.data}
            rooms={rooms.data.data}
            defenseType={defenseTypes.data.data.find((t) => t.kode === jenis)}
            onJenisChange={(j) => setSearchParams({ jenis: j }, { replace: true })}
          />
        )}
      </div>
    </section>
  )
}