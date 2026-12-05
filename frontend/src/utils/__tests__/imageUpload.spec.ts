import { describe, expect, it } from 'vitest'

import { MAX_IMAGE_BYTES, sniffImageType, validateImage } from '@/portal/tk/imageUpload'

const bytes = (...b: number[]) => new Uint8Array([...b, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0])
const JPEG = bytes(0xff, 0xd8, 0xff, 0xe0)
const PNG = bytes(0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a)
const WEBP = new Uint8Array([0x52, 0x49, 0x46, 0x46, 1, 2, 3, 4, 0x57, 0x45, 0x42, 0x50])

describe('sniffImageType', () => {
  it('mengenali JPEG, PNG, dan WebP dari byte awal', () => {
    expect(sniffImageType(JPEG)).toBe('image/jpeg')
    expect(sniffImageType(PNG)).toBe('image/png')
    expect(sniffImageType(WEBP)).toBe('image/webp')
  })

  it('menolak jenis lain (mis. teks atau skrip)', () => {
    expect(sniffImageType(new TextEncoder().encode('<script>alert(1)</script>'))).toBeNull()
    expect(sniffImageType(new Uint8Array(12))).toBeNull()
  })
})

describe('validateImage', () => {
  it('menerima gambar valid dengan ukuran wajar', () => {
    expect(validateImage({ type: 'image/png', size: 500_000 }, PNG)).toBeNull()
  })

  it('menolak file di atas 2 MB', () => {
    expect(validateImage({ type: 'image/png', size: MAX_IMAGE_BYTES + 1 }, PNG)).toMatch(/2 MB/)
  })

  it('menolak tipe yang tidak diizinkan, termasuk SVG dan GIF', () => {
    expect(validateImage({ type: 'image/svg+xml', size: 1000 }, PNG)).toMatch(/JPG, PNG, atau WebP/)
    expect(validateImage({ type: 'image/gif', size: 1000 }, PNG)).toMatch(/JPG, PNG, atau WebP/)
  })

  it('menolak file yang ekstensinya gambar tetapi isinya bukan', () => {
    const fake = new TextEncoder().encode('MZ bukan gambar')
    expect(validateImage({ type: 'image/png', size: 1000 }, fake)).toMatch(/bukan gambar/)
  })

  it('menolak bila tipe yang diklaim berbeda dengan isi file', () => {
    expect(validateImage({ type: 'image/jpeg', size: 1000 }, PNG)).toMatch(/bukan gambar/)
  })

  it('menolak file kosong', () => {
    expect(validateImage({ type: 'image/png', size: 0 }, PNG)).toMatch(/kosong/)
  })
})
