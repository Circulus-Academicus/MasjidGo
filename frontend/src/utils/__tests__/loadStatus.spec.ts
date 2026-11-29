import { describe, expect, it } from 'vitest'

import { combineStatus, type LoadStatus } from '@/utils/loadStatus'

describe('combineStatus', () => {
  it('success hanya bila semua sumber success', () => {
    expect(combineStatus('success', 'success')).toBe('success')
    expect(combineStatus('success')).toBe('success')
  })

  it('loading bila ada yang masih memuat atau belum dimulai', () => {
    expect(combineStatus('success', 'loading')).toBe('loading')
    expect(combineStatus('success', 'idle')).toBe('loading')
    expect(combineStatus('idle', 'idle')).toBe('loading')
  })

  it('error mengalahkan loading dan success', () => {
    expect(combineStatus('success', 'error')).toBe('error')
    expect(combineStatus('loading', 'error')).toBe('error')
    expect(combineStatus('error', 'idle', 'success')).toBe('error')
  })

  it('tanpa argumen dianggap success (tidak ada yang perlu dimuat)', () => {
    expect(combineStatus()).toBe('success')
  })

  it('urutan argumen tidak memengaruhi hasil', () => {
    const all: LoadStatus[] = ['idle', 'loading', 'success', 'error']

    for (const a of all) {
      for (const b of all) {
        expect(combineStatus(a, b)).toBe(combineStatus(b, a))
      }
    }
  })
})
