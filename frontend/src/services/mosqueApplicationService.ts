import { apiClient } from '@/services/apiClient'
import { fail, ok, type ServiceResult } from '@/services/shared'
import type { MosqueApplication, MosqueApplicationInput } from '@/types/mosqueApplication'

interface UploadResponse {
  path: string
  url: string
  file_name: string
}

interface BackendMosqueCreated {
  id: string
  name: string
  status: 'pending' | 'verified' | 'suspended'
  created_at: string
}

function slugifyMosque(name: string): string {
  const base = name
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
  return `${base || 'masjid'}-${Date.now().toString(36)}`
}

export async function submitMosqueApplication(
  input: MosqueApplicationInput,
): Promise<ServiceResult<MosqueApplication>> {
  if (input.mosqueName.trim().length < 3) return fail('Nama masjid minimal 3 karakter.')
  if (input.proof.size <= 0) return fail('Bukti kepengurusan wajib diunggah.')

  let skDocumentUrl: string | undefined

  if (input.proofFile) {
    const formData = new FormData()
    formData.append('file', input.proofFile)

    const uploadRes = await apiClient.post<UploadResponse>('/upload', formData)
    if (!uploadRes.ok) return uploadRes

    skDocumentUrl = uploadRes.data.path || uploadRes.data.url
  }

  const res = await apiClient.post<BackendMosqueCreated>('/mosques/', {
    name: input.mosqueName.trim(),
    slug: slugifyMosque(input.mosqueName),
    address: `${input.address.trim()}, ${input.city.trim()}`,
    lat: -6.2088,
    lng: 106.8456,
    sk_document_url: skDocumentUrl,
  })

  if (!res.ok) return res

  const { proofFile: _ignored, ...restInput } = input

  return ok({
    ...restInput,
    id: res.data.id,
    status: res.data.status === 'verified' ? 'Disetujui' : 'Menunggu Verifikasi',
    submittedAt: res.data.created_at || new Date().toISOString(),
  })
}
