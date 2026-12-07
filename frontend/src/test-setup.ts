// src/test-setup.ts — daftarkan di vitest.config (setupFiles)
import { afterAll, afterEach, beforeAll } from 'vitest'
import { server } from './mocks/server'
import { mock } from './mocks/db'

beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterEach(() => { server.resetHandlers(); mock.reset() })
afterAll(() => server.close())