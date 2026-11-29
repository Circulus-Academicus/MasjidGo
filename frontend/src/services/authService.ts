import { jamaahProfile } from '@/mocks/profile'
import type { JamaahProfile } from '@/types/jamaah'
import { fail, ok, wait, type ServiceResult } from '@/services/shared'
import { MIN_PASSWORD_LENGTH } from '@/utils/validators'

/**
 * Lapisan akses akun. SAAT INI DUMMY: tidak ada server, jadi semua permintaan
 * dianggap berhasil setelah jeda singkat. Saat API backend tersedia, cukup ganti
 * isi tiap fungsi dengan `fetch` dan petakan galat server ke `{ ok: false, message }`.
 */
export async function loginRequest(
    email: string,
    password: string,
): Promise<ServiceResult<JamaahProfile>> {
    await wait()

    if (!password) return fail('Kata sandi wajib diisi.')

    // Dummy: akun mana pun diterima dan memakai data profil contoh.
    return ok({ ...jamaahProfile, email })
}

export async function registerRequest(input: {
    name: string
    email: string
    password: string
}): Promise<ServiceResult<JamaahProfile>> {
    await wait()

    if (input.password.length < MIN_PASSWORD_LENGTH) {
        return fail(`Kata sandi minimal ${MIN_PASSWORD_LENGTH} karakter.`)
    }

    const joinedAt = new Intl.DateTimeFormat('id-ID', { month: 'long', year: 'numeric' }).format(
        new Date(),
    )

    return ok({
        name: input.name,
        email: input.email,
        phone: '',
        city: '',
        joinedAt,
        stats: { kajian: 0, tiket: 0, donasi: 0 },
    })
}

export async function changePasswordRequest(
    currentPassword: string,
    newPassword: string,
): Promise<ServiceResult<null>> {
    await wait()

    if (currentPassword === newPassword) {
        return fail('Kata sandi baru harus berbeda dari kata sandi saat ini.')
    }

    // Dummy: kata sandi saat ini belum bisa diverifikasi tanpa server.
    return ok(null)
}

export async function forgotPasswordRequest(email: string): Promise<ServiceResult<null>> {
    await wait()

    if (!email) return fail('Email wajib diisi.')

    // Server sebaiknya selalu membalas sukses agar keberadaan email tidak bocor.
    return ok(null)
}

export async function resetPasswordRequest(
    token: string,
    newPassword: string,
): Promise<ServiceResult<null>> {
    await wait()

    if (!token) return fail('Tautan reset tidak valid atau sudah kedaluwarsa.')
    if (newPassword.length < MIN_PASSWORD_LENGTH) {
        return fail(`Kata sandi minimal ${MIN_PASSWORD_LENGTH} karakter.`)
    }

    return ok(null)
}
