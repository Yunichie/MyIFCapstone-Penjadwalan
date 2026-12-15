import { getMyGroupAvailability, replaceMyGroupAvailability } from '@/api/availability'
import { queryKeys } from '@/api/query-keys'
import { JENIS_LABELS } from '@/lib/defense'
import { AvailabilityEditor } from './AvailabilityEditor'

/** /kelompok/saya/ketersediaan: the student's own group attendance time per defense type (M6-13). */
export function MyGroupAvailability() {
  return (
    <AvailabilityEditor
      id="my-group-availability"
      title="Waktu hadir kelompok"
      queryKey={queryKeys.myGroupAvailability}
      load={getMyGroupAvailability}
      save={replaceMyGroupAvailability}
      savedMessage="Waktu hadir kelompok disimpan."
      emptyNotice={(jenis, isDraft) =>
        isDraft
          ? `Bila disimpan tanpa blok, kelompok dianggap bisa hadir kapan saja di jam kerja untuk sidang ${JENIS_LABELS[jenis].toLowerCase()}.`
          : `Kelompok belum mengisi waktu hadir sidang ${JENIS_LABELS[jenis].toLowerCase()}, jadi dianggap bisa hadir kapan saja di jam kerja.`
      }
      conflictHint="Bila jam itu memang tidak bisa, hubungi koordinator agar jadwalnya dipindahkan lebih dulu."
    />
  )
}