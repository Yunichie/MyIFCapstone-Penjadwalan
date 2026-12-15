import { useSearchParams } from 'react-router'
import type { JenisSidang, KodeJenis } from '@/api/types'
import { addDays, isIsoDate, mondayOf, todayWib } from '@/lib/datetime'
import { parseJenis } from '@/lib/defense'

/**
 * `jenis` and `minggu` from the query string. Without `minggu`, the current week is shown,
 * or the first week of the defense window when today is outside it. Changing `jenis` resets `minggu`.
 */
export function useWeekParams(defenseTypes?: JenisSidang[]) {
  const [searchParams, setSearchParams] = useSearchParams()
  const jenis = parseJenis(searchParams.get('jenis'))
  const defenseType = defenseTypes?.find((t) => t.kode === jenis)
  const minggu = searchParams.get('minggu')

  const today = todayWib()
  const monday = isIsoDate(minggu)
    ? mondayOf(minggu)
    : defenseType && (today < defenseType.jendela_mulai || today > defenseType.jendela_selesai)
      ? mondayOf(defenseType.jendela_mulai)
      : mondayOf(today)
  const days = [0, 1, 2, 3, 4].map((i) => addDays(monday, i))

  const setJenis = (next: KodeJenis) => {
    const params = new URLSearchParams(searchParams)
    params.set('jenis', next)
    params.delete('minggu')
    setSearchParams(params)
  }

  const setWeek = (nextMonday: string) => {
    const params = new URLSearchParams(searchParams)
    params.set('minggu', nextMonday)
    setSearchParams(params)
  }

  return { jenis, defenseType, monday, days, setJenis, setWeek }
}