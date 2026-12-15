import type { BlokWaktu, Jadwal } from '@/api/types'
import { HALF_HOURS, minutesOfDay, toWibDateTime, wibDate } from './datetime'

/** A 30-minute slot is keyed by its WIB start: "2026-12-08T09:00". */
export function slotKey(date: string, time: string): string {
  return `${date}T${time}`
}

/** Expands blocks into the set of 30-minute slots they cover. */
export function blocksToSlots(blocks: BlokWaktu[]): Set<string> {
  const slots = new Set<string>()
  for (const block of blocks) {
    const date = wibDate(block.mulai)
    const start = minutesOfDay(block.mulai)
    const end = wibDate(block.selesai) === date ? minutesOfDay(block.selesai) : 24 * 60
    for (const time of HALF_HOURS) {
      const minutes = Number(time.slice(0, 2)) * 60 + Number(time.slice(3))
      if (minutes >= start && minutes < end) slots.add(slotKey(date, time))
    }
  }
  return slots
}

function addMinutes(time: string, minutes: number): string {
  const total = Number(time.slice(0, 2)) * 60 + Number(time.slice(3)) + minutes
  return `${String(Math.floor(total / 60)).padStart(2, '0')}:${String(total % 60).padStart(2, '0')}`
}

/** Joins adjacent slots on the same day into blocks [mulai, selesai) with +07:00 offsets. */
export function slotsToBlocks(slots: Set<string>): BlokWaktu[] {
  const blocks: { date: string; start: string; end: string }[] = []
  for (const key of [...slots].sort()) {
    const [date, time] = key.split('T')
    const last = blocks[blocks.length - 1]
    if (last && last.date === date && last.end === time) {
      last.end = addMinutes(time, 30)
    } else {
      blocks.push({ date, start: time, end: addMinutes(time, 30) })
    }
  }
  return blocks.map((b) => ({ mulai: toWibDateTime(b.date, b.start), selesai: toWibDateTime(b.date, b.end) }))
}
/** The 30-minute slots a scheduled defense occupies. */
export function slotsOf(jadwal: Jadwal): string[] {
  return [...blocksToSlots([{ mulai: jadwal.mulai, selesai: jadwal.selesai }])]
}

/** Scheduled defenses that need at least one slot not in `selected` (409 KETERSEDIAAN_DIPAKAI). */
export function schedulesOutside(schedules: Jadwal[], selected: Set<string>): Jadwal[] {
  return schedules.filter((j) => slotsOf(j).some((s) => !selected.has(s)))
}