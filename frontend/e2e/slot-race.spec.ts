import { expect, test, type APIRequestContext, type Browser, type Page, type Response } from '@playwright/test'

// FT3 target 1: two coordinator sessions book the same room and start time at once.
// Exactly one gets 201, the other 409; the losing session shows the conflict, keeps its
// inputs, and reloads the free slots without a manual refresh.

const IDENTITAS = process.env.E2E_IDENTITAS ?? 'KOOR1'
const SANDI = process.env.E2E_SANDI ?? ''
const JENIS = 'proposal'
// Supervisors in the data are always candidate examiners; E2E_PENGUJI adds lecturers who supervise no group.
const EXTRA_EXAMINERS = (process.env.E2E_PENGUJI ?? '').split(',').map((d) => d.trim()).filter(Boolean)
const MAX_GROUPS = 12

interface Group {
  kode_kelompok: string
  pembimbing: string
}
interface Slot {
  kode_ruang: string
  mulai: string
}
interface Block {
  mulai: string
}
interface Plan {
  group: Group
  examiner: string
}
interface Race {
  plans: [Plan, Plan]
  tanggal: string
  slot: Slot
}

async function apiToken(request: APIRequestContext): Promise<string> {
  const res = await request.post('/api/v1/auth/masuk', { data: { identitas: IDENTITAS, kata_sandi: SANDI } })
  const body = await res.text()
  expect(res.status(), `login ${IDENTITAS} via ${res.url()} → ${body}`).toBe(200)
  const { token, wajib_ganti_sandi } = JSON.parse(body)
  expect(wajib_ganti_sandi, `${IDENTITAS} must change the initial password first (log in once in the browser)`).toBe(false)
  return token
}

/** Upcoming working days (Mon–Fri) inside the defense window, as YYYY-MM-DD in WIB. */
function windowDays(start: string, end: string): string[] {
  const today = new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Jakarta' }).format(new Date())
  const days: string[] = []
  for (let d = new Date(`${start}T00:00:00Z`); d <= new Date(`${end}T00:00:00Z`); d.setUTCDate(d.getUTCDate() + 1)) {
    const iso = d.toISOString().slice(0, 10)
    if (iso > today && d.getUTCDay() >= 1 && d.getUTCDay() <= 5) days.push(iso)
  }
  return days
}

/** WIB date of an RFC 3339 time with a +07:00 offset. */
function wibDay(time: string): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Jakarta' }).format(new Date(time))
}

/**
 * Picks two unscheduled groups, an examiner for each, and a date with a room + start time free for both.
 * Examiners are lecturers with free time on that date. Separate panels are preferred (the loser gets
 * BENTROK_RUANG); with few available lecturers the panels may share one (BENTROK_PENGUJI). Either way
 * both sessions book the same room and start time.
 */
async function findRace(request: APIRequestContext, token: string): Promise<Race> {
  const headers = { Authorization: `Bearer ${token}` }
  const getJson = async (path: string) => {
    const res = await request.get(path, { headers })
    const body = await res.json()
    if (!res.ok()) throw new Error(`GET ${path} → ${res.status()} ${JSON.stringify(body)}`)
    return body
  }

  const types = (await getJson('/api/v1/jenis-sidang')).data as { kode: string; jendela_mulai: string; jendela_selesai: string }[]
  const type = types.find((t) => t.kode === JENIS)
  if (!type) throw new Error(`Jenis sidang ${JENIS} tidak ditemukan`)
  const days = windowDays(type.jendela_mulai, type.jendela_selesai)
  if (days.length === 0) {
    throw new Error(
      `Jendela ${JENIS} ${type.jendela_mulai}–${type.jendela_selesai} tidak punya hari kerja setelah hari ini. Ubah di halaman Jenis sidang.`,
    )
  }

  const groups = ((await getJson(`/api/v1/kelompok/belum-terjadwal?jenis=${JENIS}&per_halaman=100`)).data as Group[]).slice(
    0,
    MAX_GROUPS,
  )
  if (groups.length < 2) throw new Error(`Butuh minimal 2 kelompok belum terjadwal untuk ${JENIS}, ada ${groups.length}`)

  const all = (await getJson('/api/v1/kelompok?per_halaman=100')).data as Group[]
  const lecturers = [...new Set([...all.map((g) => g.pembimbing), ...EXTRA_EXAMINERS])]

  // Lecturers without blocks are unavailable, so only those with free time on a day can sit on a panel.
  const freeDays = new Map<string, Set<string>>()
  await Promise.all(
    lecturers.map(async (kode) => {
      const res = await request.get(`/api/v1/ketersediaan?kode_dosen=${encodeURIComponent(kode)}&jenis=${JENIS}`, { headers })
      const blocks = res.ok() ? ((await res.json()).blok as Block[]) : []
      freeDays.set(kode, new Set(blocks.map((b) => wibDay(b.mulai))))
    }),
  )
  const isFree = (kode: string, day: string) => freeDays.get(kode)?.has(day) ?? false

  const slotCache = new Map<string, Promise<Slot[]>>()
  const freeSlots = (group: Group, examiner: string, tanggal: string) => {
    const key = `${group.kode_kelompok}|${examiner}|${tanggal}`
    if (!slotCache.has(key)) {
      const params = new URLSearchParams({
        kode_kelompok: group.kode_kelompok,
        jenis: JENIS,
        tanggal,
        panel: `${group.pembimbing},${examiner}`,
      })
      slotCache.set(
        key,
        request
          .get(`/api/v1/jadwal/slot-kosong?${params}`, { headers })
          .then(async (res) => (res.ok() ? ((await res.json()).slot as Slot[]) : [])),
      )
    }
    return slotCache.get(key)!
  }

  for (const separatePanels of [true, false]) {
    for (const tanggal of days) {
      const ready = groups.filter((g) => isFree(g.pembimbing, tanggal))
      const examiners = lecturers.filter((d) => isFree(d, tanggal))
      for (let a = 0; a < ready.length; a++) {
        for (let b = a + 1; b < ready.length; b++) {
          const [ga, gb] = [ready[a], ready[b]]
          for (const ea of examiners) {
            for (const eb of examiners) {
              if (ea === ga.pembimbing || eb === gb.pembimbing) continue
              const panelA = [ga.pembimbing, ea]
              if (separatePanels && [gb.pembimbing, eb].some((d) => panelA.includes(d))) continue
              const [slotsA, slotsB] = await Promise.all([freeSlots(ga, ea, tanggal), freeSlots(gb, eb, tanggal)])
              const shared = slotsA.find((s) => slotsB.some((t) => t.kode_ruang === s.kode_ruang && t.mulai === s.mulai))
              if (shared) {
                return { plans: [{ group: ga, examiner: ea }, { group: gb, examiner: eb }], tanggal, slot: shared }
              }
            }
          }
        }
      }
    }
  }

  const withTime = lecturers.filter((d) => days.some((day) => isFree(d, day)))
  throw new Error(
    [
      `Tidak ada dua kelompok dengan slot kosong yang sama pada ${days.join(', ')}.`,
      `Dosen dengan waktu luang ${JENIS} di tanggal itu: ${withTime.join(', ') || '(tidak ada)'}.`,
      `Butuh dua kelompok belum terjadwal yang pembimbingnya punya waktu luang di tanggal yang sama, dan minimal satu dosen lain yang juga luang untuk penguji.`,
      `Dosen yang tidak pernah jadi pembimbing bisa ditambahkan sebagai calon penguji dengan E2E_PENGUJI=KODE1,KODE2.`,
      `Isi waktu luang lewat akun dosen (halaman Waktu luang saya).`,
    ].join('\n'),
  )
}

async function openSession(browser: Browser, plan: Plan, race: Race): Promise<Page> {
  const context = await browser.newContext()
  const page = await context.newPage()
  await page.goto('/#/auth/masuk')
  await page.getByLabel('Identitas').fill(IDENTITAS)
  await page.getByLabel('Kata sandi', { exact: true }).fill(SANDI)
  await page.getByRole('button', { name: 'Masuk' }).click()
  await expect(page.getByRole('button', { name: 'Masuk' })).toHaveCount(0)

  await page.goto(`/#/jadwal/baru?jenis=${JENIS}&kelompok=${encodeURIComponent(plan.group.kode_kelompok)}`)
  await expect(page.getByText(`${plan.group.pembimbing} (pembimbing)`)).toBeVisible()
  await page.getByLabel('Tanggal').selectOption(race.tanggal)
  await page.getByLabel('Kode dosen penguji').fill(plan.examiner)
  await page.getByRole('button', { name: '+ Tambah dosen' }).click()

  const time = startTime(race.slot.mulai)
  await expect(page.locator('#mulai option', { hasText: `${time}–` })).toHaveCount(1)
  await page.getByLabel('Jam mulai').selectOption(time)
  await page.getByLabel('Ruang').selectOption(race.slot.kode_ruang)
  return page
}

/** "2026-12-17T09:00:00+07:00" → "09:00" (the backend sends WIB offsets). */
function startTime(mulai: string): string {
  return mulai.slice(11, 16)
}

function isSchedulePost(res: Response): boolean {
  return res.request().method() === 'POST' && new URL(res.url()).pathname === '/api/v1/jadwal'
}

test('two sessions race for one slot: one wins, the other sees 409 and fresh slots', async ({ browser, request }) => {
  expect(SANDI, 'set E2E_SANDI to the coordinator password').not.toBe('')
  const token = await apiToken(request)
  const race = await findRace(request, token)
  const pages = await Promise.all(race.plans.map((plan) => openSession(browser, plan, race)))

  const posts = pages.map((page) => page.waitForResponse(isSchedulePost))
  await Promise.all(pages.map((page) => page.getByRole('button', { name: 'Jadwalkan', exact: true }).click()))
  const responses = await Promise.all(posts)
  const statuses = responses.map((r) => r.status())
  expect([...statuses].sort()).toEqual([201, 409])

  const winner = statuses.indexOf(201)
  const loser = 1 - winner
  const winnerPage = pages[winner]
  const loserPage = pages[loser]
  const loserPlan = race.plans[loser]
  const created = await responses[winner].json()

  try {
    // Winner: back on the unscheduled list, which no longer has the group.
    await expect(winnerPage.getByText(`${race.plans[winner].group.kode_kelompok} dijadwalkan pada`)).toBeVisible()
    await expect(
      winnerPage.getByRole('link', { name: `Jadwalkan ${race.plans[winner].group.kode_kelompok}` }),
    ).toHaveCount(0)

    // Loser: server message, inputs kept, slot pick cleared, free slots reloaded.
    const conflict = await responses[loser].json()
    const alert = loserPage.getByRole('alert').first()
    await expect(alert).toContainText(conflict.error.pesan)
    await expect(alert).not.toContainText(conflict.error.kode)
    await expect(loserPage.getByLabel('Tanggal')).toHaveValue(race.tanggal)
    await expect(loserPage.getByText(loserPlan.examiner, { exact: true })).toBeVisible()
    await expect(loserPage.getByLabel('Jam mulai')).toHaveValue('')

    // The taken room is no longer offered at that start time.
    const time = startTime(race.slot.mulai)
    const timeOption = loserPage.locator('#mulai option', { hasText: `${time}–` })
    if ((await timeOption.count()) > 0) {
      await loserPage.getByLabel('Jam mulai').selectOption(time)
      await expect(loserPage.locator(`#kode_ruang option[value="${race.slot.kode_ruang}"]`)).toHaveCount(0)
    }
  } finally {
    // Cancel the winning schedule so the test can run again (the group returns to "Belum terjadwal").
    await request.post(`/api/v1/jadwal/${created.id}/batal`, { headers: { Authorization: `Bearer ${token}` } })
    await Promise.all(pages.map((page) => page.context().close()))
  }
})