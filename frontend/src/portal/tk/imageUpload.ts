/** Aturan unggah gambar untuk poster Kajian dan foto Jumat Berkah (divalidasi di browser). */
export const MAX_IMAGE_BYTES = 2 * 1024 * 1024 // 2 MB
export const ALLOWED_IMAGE_TYPES = ['image/jpeg', 'image/png', 'image/webp'] as const
export type AllowedImageType = (typeof ALLOWED_IMAGE_TYPES)[number]

/**
 * Mengenali jenis gambar dari byte awal file (bukan dari nama/ekstensi yang mudah dipalsukan).
 * Mengembalikan null bila bukan JPEG, PNG, atau WebP.
 */
export function sniffImageType(head: Uint8Array): AllowedImageType | null {
  const startsWith = (sig: number[], offset = 0) => sig.every((b, i) => head[offset + i] === b)

  if (startsWith([0xff, 0xd8, 0xff])) return 'image/jpeg'
  if (startsWith([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a])) return 'image/png'
  // WebP: "RIFF" .... "WEBP"
  if (startsWith([0x52, 0x49, 0x46, 0x46]) && startsWith([0x57, 0x45, 0x42, 0x50], 8)) {
    return 'image/webp'
  }

  return null
}

/** Pesan galat untuk pengguna, atau null bila file boleh diproses. */
export function validateImage(
  file: { type: string; size: number },
  head: Uint8Array,
): string | null {
  if (file.size <= 0) return 'File gambar kosong.'
  if (file.size > MAX_IMAGE_BYTES) return 'Ukuran gambar maksimal 2 MB.'
  if (!(ALLOWED_IMAGE_TYPES as readonly string[]).includes(file.type)) {
    return 'Format gambar harus JPG, PNG, atau WebP.'
  }

  const real = sniffImageType(head)
  if (!real || real !== file.type) return 'Isi file bukan gambar JPG, PNG, atau WebP yang valid.'

  return null
}
