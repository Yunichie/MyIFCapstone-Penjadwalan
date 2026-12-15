import { describe, expect, it } from 'vitest'
import { parseCsv, toCsv } from './csv'

describe('csv', () => {
  it('reads quoted fields with commas, escaped quotes, BOM, and CRLF', () => {
    const text = '﻿kode_dosen,nama\r\nRWS,"Dr. Ratna Widyasari, S.Kom., M.Kom."\r\nX,"a ""b"""\r\n\r\n'
    expect(parseCsv(text)).toEqual([
      ['kode_dosen', 'nama'],
      ['RWS', 'Dr. Ratna Widyasari, S.Kom., M.Kom.'],
      ['X', 'a "b"'],
    ])
  })

  it('quotes fields that need it', () => {
    expect(toCsv([['a', 'b, c', 'd "e"']])).toBe('a,"b, c","d ""e"""\n')
  })
})