import { apiClient } from '@/services/apiClient'
import type { ApiMosque, ApiMosqueMember, ApiUploadResponse } from '@/services/apiTypes'
import { cityFromAddress } from '@/services/mappers'
import { fail, ok, type ServiceResult } from '@/services/shared'
import type {
  MosqueApplication,
  MosqueApplicationInput,
  MosqueApplicationStatus,
} from '@/types/mosqueApplication'

const DEFAULT_LAT = -6.2088
const DEFAULT_LNG = 106.8456

function makeSlug(name: string): string {
  const base = name
    .toLowerCase()
    .normalize('NFKD')
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 80)

  const suffix = Date.now().toString(36).slice(-5)

  return `${base || 'masjid'}-${suffix}`
}

function mapStatus(status: string | undefined): MosqueApplicationStatus {
  if (status === 'verified') return 'Disetujui'
  if (status === 'suspended') return 'Ditolak'

  return 'Menunggu Verifikasi'
}

function mapMosqueToApplication(mosque: ApiMosque): MosqueApplication {
  return {
    id: mosque.id,
    mosqueName: mosque.name,
    address: mosque.address,
    city: cityFromAddress(mosque.address),
    lat: mosque.lat,
    lng: mosque.lng,
    chairmanName: '',
    phone: '',
    note: '',
    proof: { name: 'Bukti kepengurusan', size: 0, type: '' },
    status: mapStatus(mosque.status),
    submittedAt: mosque.created_at,
  }
}

async function uploadProof(file: File): Promise<ServiceResult<ApiUploadResponse>> {
  const form = new FormData()
  form.append('file', file)

  return apiClient.post<ApiUploadResponse>('/upload', form)
}

/**
 * Pengajuan masjid memakai endpoint backend: unggah SK kepengurusan ke
 * `/upload`, lalu buat masjid lewat `POST /mosques`. Status verifikasi dibaca
 * kembali dari `GET /me/mosques`.
 */
export async function submitMosqueApplication(
  input: MosqueApplicationInput,
): Promise<ServiceResult<MosqueApplication>> {
  if (input.mosqueName.trim().length < 3) {
    return fail('Nama masjid minimal 3 karakter.')
  }

  if (!input.proofFile || input.proofFile.size <= 0) {
    return fail('Bukti kepengurusan wajib diunggah.')
  }

  const upload = await uploadProof(input.proofFile)
  if (!upload.ok) return upload

  const lat = Number.isFinite(input.lat) ? input.lat : DEFAULT_LAT
  const lng = Number.isFinite(input.lng) ? input.lng : DEFAULT_LNG

  const created = await apiClient.post<ApiMosque>('/mosques', {
    name: input.mosqueName.trim(),
    slug: makeSlug(input.mosqueName),
    address: `${input.address.trim()}, ${input.city.trim()}`,
    lat,
    lng,
    sk_document_url: upload.data.path,
  })

  if (!created.ok) return created

  return ok({
    ...input,
    proofFile: undefined,
    id: created.data.id,
    status: mapStatus(created.data.status),
    submittedAt: created.data.created_at,
  })
}

/** Pengajuan aktif pengguna (bila ada) dari `GET /me/mosques`. */
export async function fetchMosqueApplication(): Promise<ServiceResult<MosqueApplication | null>> {
  const result = await apiClient.get<ApiMosqueMember[] | null>('/me/mosques')

  if (!result.ok) return result

  const mosques = (result.data ?? [])
    .map((member) => member.mosque)
    .filter((mosque): mosque is ApiMosque => Boolean(mosque))

  const latest = mosques.sort((a, b) => b.created_at.localeCompare(a.created_at))[0]

  return ok(latest ? mapMosqueToApplication(latest) : null)
}
