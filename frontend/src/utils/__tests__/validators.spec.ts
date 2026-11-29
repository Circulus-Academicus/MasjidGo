import { describe, expect, it } from 'vitest'

import {
  MIN_PASSWORD_LENGTH,
  PROOF_MAX_BYTES,
  getProofError,
  getSafeRedirect,
  isValidEmail,
  isValidNewPassword,
  isValidPhone,
} from '@/utils/validators'

describe('isValidEmail', () => {
  const cases: [string, boolean][] = [
    ['nama@email.com', true],
    ['  nama@email.com  ', true],
    ['a@b.co', true],
    ['nama@email', false],
    ['nama.email.com', false],
    ['nama @email.com', false],
    ['', false],
  ]

  for (const [input, expected] of cases) {
    it(`${JSON.stringify(input)} → ${expected}`, () => {
      expect(isValidEmail(input)).toBe(expected)
    })
  }
})

describe('isValidNewPassword', () => {
  it(`menolak kurang dari ${MIN_PASSWORD_LENGTH} karakter`, () => {
    expect(isValidNewPassword('a'.repeat(MIN_PASSWORD_LENGTH - 1))).toBe(false)
  })

  it(`menerima tepat ${MIN_PASSWORD_LENGTH} karakter`, () => {
    expect(isValidNewPassword('a'.repeat(MIN_PASSWORD_LENGTH))).toBe(true)
  })
})

describe('getSafeRedirect', () => {
  const cases: [unknown, string][] = [
    ['/profil/tiket/3', '/profil/tiket/3'],
    ['/tiket?jenis=jumat-berkah', '/tiket?jenis=jumat-berkah'],
    ['/masuk-lagi-halaman', '/masuk-lagi-halaman'],
    // Upaya open redirect harus jatuh ke beranda.
    ['//evil.com', '/'],
    ['https://evil.com', '/'],
    ['/\\evil.com', '/'],
    ['javascript:alert(1)', '/'],
    // Halaman auth tidak boleh jadi tujuan (mencegah perulangan).
    ['/masuk', '/'],
    ['/masuk?redirect=/profil', '/'],
    ['/daftar', '/'],
    ['/lupa-password', '/'],
    // Bukan string.
    [undefined, '/'],
    [['/a', '/b'], '/'],
    ['', '/'],
  ]

  for (const [input, expected] of cases) {
    it(`${JSON.stringify(input)} → ${expected}`, () => {
      expect(getSafeRedirect(input)).toBe(expected)
    })
  }

  it('memakai nilai cadangan yang diberikan', () => {
    expect(getSafeRedirect('//evil.com', '/profil')).toBe('/profil')
  })
})

describe('isValidPhone', () => {
  const cases: [string, boolean][] = [
    ['+62 812-3456-7890', true],
    ['081234567890', true],
    ['(0271) 123456', true],
    ['12345', false],
    ['abc12345678', false],
    ['+62 812 3456 7890 1234 5', false],
    ['', false],
  ]

  for (const [input, expected] of cases) {
    it(`${JSON.stringify(input)} → ${expected}`, () => {
      expect(isValidPhone(input)).toBe(expected)
    })
  }
})

describe('getProofError', () => {
  it('menerima PDF, JPG, dan PNG dalam batas ukuran', () => {
    expect(getProofError({ type: 'application/pdf', size: 1000 })).toBeNull()
    expect(getProofError({ type: 'image/jpeg', size: 1000 })).toBeNull()
    expect(getProofError({ type: 'image/png', size: PROOF_MAX_BYTES })).toBeNull()
  })

  it('menolak berkas di atas batas ukuran', () => {
    expect(getProofError({ type: 'image/png', size: PROOF_MAX_BYTES + 1 })).toContain('5 MB')
  })

  it('menolak format selain PDF/JPG/PNG', () => {
    expect(getProofError({ type: 'application/x-msdownload', size: 10 })).toContain('PDF')
    expect(getProofError({ type: '', size: 10 })).toContain('PDF')
  })
})
