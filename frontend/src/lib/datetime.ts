// All times are shown in WIB and sent as RFC 3339 with +07:00. End times come from the server.
const TIME_ZONE = 'Asia/Jakarta'

const timeFormat = new Intl.DateTimeFormat('id-ID', {
  timeZone: TIME_ZONE,
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

const dateFormat = new Intl.DateTimeFormat('id-ID', {
  timeZone: TIME_ZONE,
  weekday: 'long',
  day: 'numeric',
  month: 'short',
  year: 'numeric',
})

const isoDateFormat = new Intl.DateTimeFormat('en-CA', { timeZone: TIME_ZONE })

/** "09:00" */
export function formatTime(iso: string): string {
  const parts = timeFormat.formatToParts(new Date(iso))
  const get = (type: string) => parts.find((p) => p.type === type)?.value ?? '00'
  return `${get('hour')}:${get('minute')}`
}

/** "Selasa, 8 Des 2026" */
export function formatDate(iso: string): string {
  return dateFormat.format(new Date(iso))
}

/** "Selasa, 8 Des 2026" from a date-only value "2026-12-08". */
export function formatDateOnly(date: string): string {
  return formatDate(`${date}T00:00:00+07:00`)
}

/** WIB calendar date "2026-12-08" of a date-time. */
export function wibDate(iso: string): string {
  return isoDateFormat.format(new Date(iso))
}

/** "2026-12-08" + "09:00" → "2026-12-08T09:00:00+07:00" */
export function toWibDateTime(date: string, time: string): string {
  return `${date}T${time}:00+07:00`
}


/** Monday–Friday dates from start to end inclusive ("YYYY-MM-DD"). */
export function workingDays(start: string, end: string): string[] {
  const days: string[] = []
  for (let d = new Date(`${start}T00:00:00Z`); d <= new Date(`${end}T00:00:00Z`); d.setUTCDate(d.getUTCDate() + 1)) {
    const weekday = d.getUTCDay()
    if (weekday !== 0 && weekday !== 6) days.push(d.toISOString().slice(0, 10))
  }
  return days
}
/** Working hours in minutes since midnight WIB (07:00–20:00). */
export const WORK_START_MINUTES = 7 * 60
export const WORK_END_MINUTES = 20 * 60

/** "07:00", "07:30", … "19:30": every 30-minute start inside working hours. */
export const HALF_HOURS: string[] = Array.from(
  { length: (WORK_END_MINUTES - WORK_START_MINUTES) / 30 },
  (_, i) => toClock(WORK_START_MINUTES + i * 30),
)

function toClock(minutes: number): string {
  return `${String(Math.floor(minutes / 60)).padStart(2, '0')}:${String(minutes % 60).padStart(2, '0')}`
}

/** Minutes since midnight WIB of a date-time. */
export function minutesOfDay(iso: string): number {
  const [h, m] = formatTime(iso).split(':').map(Number)
  return h * 60 + m
}

/** Today's WIB date "YYYY-MM-DD". */
export function todayWib(): string {
  return isoDateFormat.format(new Date())
}

export function isIsoDate(value: string | null): value is string {
  return !!value && /^\d{4}-\d{2}-\d{2}$/.test(value) && !Number.isNaN(Date.parse(`${value}T00:00:00Z`))
}

export function addDays(date: string, days: number): string {
  const d = new Date(`${date}T00:00:00Z`)
  d.setUTCDate(d.getUTCDate() + days)
  return d.toISOString().slice(0, 10)
}

/** Monday of the week that contains the date. */
export function mondayOf(date: string): string {
  const weekday = new Date(`${date}T00:00:00Z`).getUTCDay()
  return addDays(date, -((weekday + 6) % 7))
}

const dayHeaderFormat = new Intl.DateTimeFormat('id-ID', {
  timeZone: 'UTC',
  weekday: 'short',
  day: 'numeric',
  month: 'short',
})

/** "Sen, 7 Des" from "2026-12-07". */
export function formatDayHeader(date: string): string {
  return dayHeaderFormat.format(new Date(`${date}T00:00:00Z`))
}

const dayMonthYearFormat = new Intl.DateTimeFormat('id-ID', {
  timeZone: 'UTC',
  day: 'numeric',
  month: 'short',
  year: 'numeric',
})

/** "7–11 Des 2026", or "29 Des 2026 – 2 Jan 2027" across months. */
export function formatWeekRange(monday: string): string {
  const friday = addDays(monday, 4)
  if (monday.slice(0, 7) === friday.slice(0, 7)) {
    return `${Number(monday.slice(8))}–${dayMonthYearFormat.format(new Date(`${friday}T00:00:00Z`))}`
  }
  const format = (d: string) => dayMonthYearFormat.format(new Date(`${d}T00:00:00Z`))
  return `${format(monday)} – ${format(friday)}`
}