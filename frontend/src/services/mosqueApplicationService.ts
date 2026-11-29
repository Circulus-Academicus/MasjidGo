import { fail, ok, wait, type ServiceResult } from '@/services/shared'
import type { MosqueApplication, MosqueApplicationInput } from '@/types/mosqueApplication'

/**
 * Pengajuan pendaftaran masjid. SAAT INI DUMMY: pengajuan langsung berstatus
 * "Menunggu Verifikasi". Perubahan status (disetujui/ditolak) dilakukan admin
 * di sisi backend, bukan di portal jamaah.
 */
export async function submitMosqueApplication(
  input: MosqueApplicationInput,
): Promise<ServiceResult<MosqueApplication>> {
  await wait()

  if (input.mosqueName.trim().length < 3) return fail('Nama masjid minimal 3 karakter.')
  if (input.proof.size <= 0) return fail('Bukti kepengurusan wajib diunggah.')

  return ok({
    ...input,
    id: `MSJ-${Date.now().toString(36).toUpperCase()}`,
    status: 'Menunggu Verifikasi',
    submittedAt: new Date().toISOString(),
  })
}
