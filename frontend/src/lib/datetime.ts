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