// Aligned with internal/penjadwalan validation; messages reuse the backend's detail wording.
import { z } from 'zod'
import type { JenisSidang } from '@/api/types'

const REQUIRED = 'Wajib diisi'

/** KodeDosen pattern from openapi.yaml. */
export const LECTURER_CODE = /^[A-Za-z0-9]{2,10}$/

export function makeScheduleSchema(defenseType?: JenisSidang) {
  return z.object({
    kode_kelompok: z.string().min(1, REQUIRED),
    tanggal: z
      .string()
      .min(1, REQUIRED)
      .refine(
        (d) => !defenseType || (d >= defenseType.jendela_mulai && d <= defenseType.jendela_selesai),
        `Di luar jendela tanggal sidang ${defenseType?.kode ?? ''}`.trim(),
      ),
    kode_ruang: z.string().min(1, REQUIRED),
    mulai: z.string().min(1, REQUIRED),
    panel: z
      .array(z.string())
      .min(1, REQUIRED)
      .refine(
        (p) => !defenseType || (p.length >= defenseType.panel_min && p.length <= defenseType.panel_maks),
        `Harus berisi ${defenseType?.panel_min} sampai ${defenseType?.panel_maks} dosen`,
      ),
  })
}

export type ScheduleValues = z.infer<ReturnType<typeof makeScheduleSchema>>

export const SCHEDULE_FIELDS = ['kode_kelompok', 'tanggal', 'kode_ruang', 'mulai', 'panel'] as const

/** The group dropdown shows the first 100 unscheduled groups (per_halaman maximum). */
export const GROUP_OPTIONS_PARAMS = { halaman: 1, per_halaman: 100 } as const