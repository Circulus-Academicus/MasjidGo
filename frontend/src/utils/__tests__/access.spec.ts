import { describe, expect, it } from 'vitest'

import { decideAccess } from '@/utils/access'

const target = { fullPath: '/donasi/2' }

describe('decideAccess: fitur yang butuh login (donasi, kajian, Jumat Berkah, profil)', () => {
  it('tamu diarahkan ke halaman masuk dan membawa tujuan semula', () => {
    expect(decideAccess({ requiresAuth: true }, false, target)).toEqual({
      allow: false,
      reason: 'login-required',
      redirect: { path: '/masuk', query: { redirect: '/donasi/2' } },
    })
  })

  it('tujuan semula yang berisi query ikut terbawa utuh', () => {
    const decision = decideAccess({ requiresAuth: true }, false, {
      fullPath: '/tiket?jenis=jumat-berkah',
    })

    expect(decision).toEqual({
      allow: false,
      reason: 'login-required',
      redirect: { path: '/masuk', query: { redirect: '/tiket?jenis=jumat-berkah' } },
    })
  })

  it('pengguna yang sudah masuk boleh membuka', () => {
    expect(decideAccess({ requiresAuth: true }, true, target)).toEqual({ allow: true })
  })
})

describe('decideAccess: fitur umum untuk tamu', () => {
  it('halaman tanpa penanda boleh dibuka tamu maupun pengguna masuk', () => {
    expect(decideAccess({}, false, { fullPath: '/jelajahi' })).toEqual({ allow: true })
    expect(decideAccess({}, true, { fullPath: '/jelajahi' })).toEqual({ allow: true })
  })
})

describe('decideAccess: halaman khusus tamu (masuk, daftar, lupa password)', () => {
  it('tamu boleh membuka', () => {
    expect(decideAccess({ guestOnly: true }, false, { fullPath: '/masuk' })).toEqual({
      allow: true,
    })
  })

  it('yang sudah masuk dikembalikan ke beranda', () => {
    expect(decideAccess({ guestOnly: true }, true, { fullPath: '/masuk' })).toEqual({
      allow: false,
      reason: 'already-logged-in',
      redirect: { path: '/' },
    })
  })

  it('yang sudah masuk dikembalikan ke tujuan aman dari parameter redirect', () => {
    const decision = decideAccess({ guestOnly: true }, true, {
      fullPath: '/masuk?redirect=/donasi',
      redirectParam: '/donasi',
    })

    expect(decision).toEqual({
      allow: false,
      reason: 'already-logged-in',
      redirect: { path: '/donasi' },
    })
  })

  it('parameter redirect berbahaya diabaikan', () => {
    for (const evil of ['//evil.com', 'https://evil.com', 'javascript:alert(1)']) {
      const decision = decideAccess({ guestOnly: true }, true, {
        fullPath: '/masuk',
        redirectParam: evil,
      })

      expect(decision).toEqual({
        allow: false,
        reason: 'already-logged-in',
        redirect: { path: '/' },
      })
    }
  })
})
