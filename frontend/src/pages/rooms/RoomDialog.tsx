import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useQueryClient } from '@tanstack/react-query'
import { isApiError } from '@/api/errors'
import { queryKeys } from '@/api/query-keys'
import { createRoom, updateRoom } from '@/api/rooms'
import type { Ruang, RuangUbah } from '@/api/types'
import { Modal } from '@/components/Modal'
import { TextField } from '@/components/TextField'
import { applyServerErrors } from '@/lib/form-errors'

const roomSchema = z.object({
  kode: z
    .string()
    .trim()
    .regex(/^[A-Za-z0-9-]{1,20}$/, 'Harus 1–20 huruf, angka, atau tanda -'),
  nama: z.string().trim().min(1, 'Wajib diisi').max(100, 'Maksimal 100 karakter'),
  kapasitas: z
    .string()
    .trim()
    .refine((v) => v === '' || (/^\d+$/.test(v) && Number(v) >= 1), 'Minimal 1 atau dikosongkan'),
  aktif: z.boolean(),
})
type RoomValues = z.infer<typeof roomSchema>
const ROOM_FIELDS = ['kode', 'nama', 'kapasitas', 'aktif'] as const

const primaryButton =
  'rounded bg-brand-navy px-4 py-2 text-sm font-medium text-white hover:bg-brand-navy-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:bg-slate-400'
const secondaryButton =
  'rounded border border-slate-300 bg-white px-4 py-2 text-sm font-medium hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:opacity-50'

interface RoomDialogProps {
  /** Without a room the dialog adds a new one. */
  room?: Ruang
  onClose: () => void
  onDone: (message: string) => void
}

function changes(room: Ruang, values: RoomValues): RuangUbah {
  const body: RuangUbah = {}
  const kapasitas = values.kapasitas === '' ? null : Number(values.kapasitas)
  if (values.nama !== room.nama) body.nama = values.nama
  if (kapasitas !== (room.kapasitas ?? null)) body.kapasitas = kapasitas
  if (values.aktif !== (room.aktif ?? true)) body.aktif = values.aktif
  return body
}

export function RoomDialog({ room, onClose, onDone }: RoomDialogProps) {
  const queryClient = useQueryClient()
  const [formError, setFormError] = useState<string | null>(null)
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<RoomValues>({
    resolver: zodResolver(roomSchema),
    defaultValues: {
      kode: room?.kode ?? '',
      nama: room?.nama ?? '',
      kapasitas: room?.kapasitas ? String(room.kapasitas) : '',
      aktif: room?.aktif ?? true,
    },
  })

  const onSubmit = async (values: RoomValues) => {
    setFormError(null)
    try {
      if (room) {
        const body = changes(room, values)
        if (Object.keys(body).length === 0) return onClose()
        await updateRoom(room.kode, body)
      } else {
        await createRoom({
          kode: values.kode,
          nama: values.nama,
          kapasitas: values.kapasitas === '' ? null : Number(values.kapasitas),
          aktif: values.aktif,
        })
      }
      void queryClient.invalidateQueries({ queryKey: queryKeys.rooms })
      void queryClient.invalidateQueries({ queryKey: queryKeys.schedules })
      onDone(room ? `Ruang ${room.kode} diperbarui.` : `Ruang ${values.kode} ditambahkan.`)
    } catch (error) {
      if (isApiError(error) && error.kode === 'RUANG_SUDAH_ADA') {
        setError('kode', { type: 'server', message: error.pesan }, { shouldFocus: true })
        return
      }
      setFormError(applyServerErrors(error, setError, ROOM_FIELDS))
    }
  }

  return (
    <Modal title={room ? `Ubah ruang ${room.kode}` : 'Tambah ruang'} onClose={onClose} busy={isSubmitting}>
      <form noValidate onSubmit={handleSubmit(onSubmit)} className="space-y-4">
        {formError && (
          <p role="alert" className="rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-900">
            {formError}
          </p>
        )}
        <TextField
          label="Kode"
          {...register('kode')}
          readOnly={!!room}
          hint={room ? 'Kode ruang tidak bisa diubah.' : 'Contoh: IF-101'}
          error={errors.kode?.message}
        />
        <TextField label="Nama" {...register('nama')} error={errors.nama?.message} />
        <TextField
          label="Kapasitas"
          inputMode="numeric"
          {...register('kapasitas')}
          error={errors.kapasitas?.message}
        />
        <div className="flex items-center gap-2">
          <input
            id="room-aktif"
            type="checkbox"
            {...register('aktif')}
            className="size-4 accent-brand-navy focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue"
          />
          <label htmlFor="room-aktif" className="text-sm text-slate-800">
            Aktif
          </label>
        </div>
        <div className="flex justify-end gap-2">
          <button type="button" onClick={onClose} disabled={isSubmitting} className={secondaryButton}>
            Batal
          </button>
          <button type="submit" disabled={isSubmitting} className={primaryButton}>
            {isSubmitting ? 'Menyimpan…' : 'Simpan'}
          </button>
        </div>
      </form>
    </Modal>
  )
}