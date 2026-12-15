import { describe, expect, it } from 'vitest'
import { blocksToSlots, slotsToBlocks } from './availability'

describe('availability slots', () => {
  it('joins adjacent slots on the same day into one block', () => {
    const slots = new Set(['2026-12-08T09:30', '2026-12-08T09:00', '2026-12-08T11:00', '2026-12-09T09:00'])
    expect(slotsToBlocks(slots)).toEqual([
      { mulai: '2026-12-08T09:00:00+07:00', selesai: '2026-12-08T10:00:00+07:00' },
      { mulai: '2026-12-08T11:00:00+07:00', selesai: '2026-12-08T11:30:00+07:00' },
      { mulai: '2026-12-09T09:00:00+07:00', selesai: '2026-12-09T09:30:00+07:00' },
    ])
  })

  it('expands blocks into slots, including blocks sent in UTC', () => {
    const slots = blocksToSlots([
      { mulai: '2026-12-08T09:00:00+07:00', selesai: '2026-12-08T10:00:00+07:00' },
      { mulai: '2026-12-09T12:00:00Z', selesai: '2026-12-09T12:30:00Z' },
    ])
    expect([...slots].sort()).toEqual(['2026-12-08T09:00', '2026-12-08T09:30', '2026-12-09T19:00'])
  })
})