// src/mocks/browser.ts — dipakai hanya bila VITE_MOCK=msw (lihat main.tsx)
import { setupWorker } from 'msw/browser'
import { handlers } from './handlers'
import { mock } from './db'

export const worker = setupWorker(...handlers)

// Kontrol skenario dari console DevTools: __mock.stealNextSchedule(), __mock.failNext(401, 'TIDAK_TERAUTENTIKASI'), dst.
Object.assign(window, { __mock: mock })