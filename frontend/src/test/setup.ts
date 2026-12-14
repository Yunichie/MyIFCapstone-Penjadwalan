import { afterEach } from 'vitest'
import { cleanup } from '@testing-library/react'

// Bersihkan DOM setelah setiap tes (globals Vitest tidak dipakai).
afterEach(() => {
  cleanup()
})