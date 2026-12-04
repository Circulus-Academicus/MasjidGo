import { fail, ok, type ServiceResult } from '@/services/shared'

export const PROFILE_PHOTO_MAX_MB = 3
export const PROFILE_PHOTO_ACCEPT = 'image/jpeg,image/png,image/webp'

const PROFILE_PHOTO_TYPES = ['image/jpeg', 'image/png', 'image/webp']
const PROFILE_PHOTO_MAX_BYTES = PROFILE_PHOTO_MAX_MB * 1024 * 1024
const AVATAR_SIZE = 400
const AVATAR_QUALITY = 0.86

function readFileAsDataUrl(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()

    reader.onload = () => {
      if (typeof reader.result === 'string') resolve(reader.result)
      else reject(new Error('Foto tidak dapat dibaca.'))
    }
    reader.onerror = () => reject(new Error('Foto tidak dapat dibaca.'))
    reader.readAsDataURL(file)
  })
}

function loadImage(src: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const image = new Image()

    image.onload = () => resolve(image)
    image.onerror = () => reject(new Error('Foto tidak dapat dibuka.'))
    image.src = src
  })
}

/**
 * Menyiapkan foto profil di sisi klien: validasi format/ukuran, potong menjadi
 * persegi, lalu kompres agar aman disimpan di sesi.
 *
 * Saat backend sudah punya endpoint unggah foto profil, fungsi ini bisa
 * diganti dengan `apiClient.post<ApiUploadResponse>('/me/avatar', form)` dan
 * mengembalikan URL dari server.
 */
export async function prepareProfilePhoto(
  file: File,
): Promise<ServiceResult<string>> {
  if (!PROFILE_PHOTO_TYPES.includes(file.type)) {
    return fail('Format foto harus JPG, PNG, atau WEBP.')
  }

  if (file.size > PROFILE_PHOTO_MAX_BYTES) {
    return fail(`Ukuran foto maksimal ${PROFILE_PHOTO_MAX_MB} MB.`)
  }

  try {
    const source = await readFileAsDataUrl(file)
    const image = await loadImage(source)
    const side = Math.min(image.naturalWidth, image.naturalHeight)

    if (!side) return fail('Ukuran foto tidak valid.')

    const canvas = document.createElement('canvas')
    canvas.width = AVATAR_SIZE
    canvas.height = AVATAR_SIZE

    const context = canvas.getContext('2d')
    if (!context) return fail('Foto tidak dapat diproses di perangkat ini.')

    const sourceX = (image.naturalWidth - side) / 2
    const sourceY = (image.naturalHeight - side) / 2

    // Latar putih menjaga PNG transparan tetap terlihat rapi saat dijadikan JPEG.
    context.fillStyle = '#ffffff'
    context.fillRect(0, 0, AVATAR_SIZE, AVATAR_SIZE)
    context.drawImage(
      image,
      sourceX,
      sourceY,
      side,
      side,
      0,
      0,
      AVATAR_SIZE,
      AVATAR_SIZE,
    )

    return ok(canvas.toDataURL('image/jpeg', AVATAR_QUALITY))
  } catch {
    return fail('Foto tidak dapat diproses. Coba pilih foto lain.')
  }
}
