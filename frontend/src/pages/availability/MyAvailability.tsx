import { getMyAvailability, replaceMyAvailability } from '@/api/availability'
import { queryKeys } from '@/api/query-keys'
import { ReminderBanner } from '@/components/ReminderBanner'
import { JENIS_LABELS } from '@/lib/defense'
import { MyScheduleList } from '@/pages/my-schedules/MyScheduleList'
import { AvailabilityEditor } from './AvailabilityEditor'

/** /ketersediaan/saya: a lecturer's own free time per defense type (M6-03). */
export function MyAvailability() {
  return (
    <AvailabilityEditor
      id="my-availability"
      title="Waktu luang saya"
      queryKey={queryKeys.myAvailability}
      load={getMyAvailability}
      save={replaceMyAvailability}
      savedMessage="Waktu luang disimpan."
      emptyNotice={(jenis, isDraft) =>
        isDraft
          ? `Bila disimpan tanpa blok, Anda dianggap tidak tersedia untuk sidang ${JENIS_LABELS[jenis].toLowerCase()}.`
          : `Anda belum mengisi waktu luang sidang ${JENIS_LABELS[jenis].toLowerCase()}, jadi belum bisa dijadwalkan sebagai penguji.`
      }
      conflictHint="Bila jam itu memang tidak bisa, minta koordinator memindahkan jadwalnya lebih dulu."
      top={<ReminderBanner peran="dosen" />}
      aside={<MyScheduleList />}
    />
  )
}