import { api } from './api'
import { normalizeRelativeFilePath } from '@/utils/path'
import type {
  Mosque,
  MosqueMember,
  MosqueVerification,
  MemberRole,
} from '@/types'

export interface CreateMosquePayload {
  name: string
  slug: string
  address: string
  lat: number
  lng: number
  qris_ref?: string
  dmi_number?: string
  sk_document_url?: string
}

export interface UpdateMosquePayload {
  name?: string
  address?: string
  lat?: number
  lng?: number
  qris_ref?: string
}

export interface SubmitVerificationPayload {
  sk_document_url: string
  dmi_number?: string
}

export interface MosqueFilterParams {
  lat?: number
  lng?: number
  radius_km?: number
  q?: string
  limit?: number
}

export const mosqueService = {
  listMosques(params?: MosqueFilterParams): Promise<Mosque[]> {
    return api.get<Mosque[]>('/mosques', {
      params: params as Record<string, string | number | boolean | undefined>,
    })
  },

  getMosque(id: string): Promise<Mosque> {
    return api.get<Mosque>(`/mosques/${id}`)
  },

  createMosque(payload: CreateMosquePayload): Promise<Mosque> {
    return api.post<Mosque>('/mosques', {
      ...payload,
      sk_document_url: payload.sk_document_url
        ? normalizeRelativeFilePath(payload.sk_document_url)
        : undefined,
    })
  },

  updateMosque(id: string, payload: UpdateMosquePayload): Promise<Mosque> {
    return api.patch<Mosque>(`/mosques/${id}`, payload)
  },

  // KYC Verification
  submitVerification(
    id: string,
    payload: SubmitVerificationPayload | FormData
  ): Promise<MosqueVerification> {
    if (payload instanceof FormData) {
      return api.post<MosqueVerification>(`/mosques/${id}/verification`, payload)
    }
    return api.post<MosqueVerification>(`/mosques/${id}/verification`, {
      ...payload,
      sk_document_url: normalizeRelativeFilePath(payload.sk_document_url),
    })
  },

  // Upload SK Document using multipart/form-data
  async uploadSkDocument(
    file: File
  ): Promise<{ url: string; path: string; file_name: string }> {
    const cleanName = file.name.replace(/[^a-zA-Z0-9._-]/g, '_')
    const fallbackPath = `private/kyc/${cleanName}`
    const formData = new FormData()
    formData.append('file', file)

    const res = await api.post<{ url?: string; path?: string; file_name?: string }>(
      '/upload',
      formData
    )
    const rawPath = res.path || res.url || fallbackPath
    const normalized = normalizeRelativeFilePath(rawPath, file.name)
    return {
      url: res.url || `/${normalized}`,
      path: normalized,
      file_name: res.file_name || file.name,
    }
  },

  getVerification(id: string): Promise<MosqueVerification> {
    return api.get<MosqueVerification>(`/mosques/${id}/verification`)
  },

  // Committee / Members
  listMembers(mosqueId: string): Promise<MosqueMember[]> {
    return api.get<MosqueMember[]>(`/mosques/${mosqueId}/members`)
  },

  inviteMember(mosqueId: string, phone: string, role: MemberRole): Promise<MosqueMember> {
    return api.post<MosqueMember>(`/mosques/${mosqueId}/members`, {
      phone,
      member_role: role,
    })
  },

  removeMember(mosqueId: string, userId: string): Promise<{ message?: string }> {
    return api.delete<{ message?: string }>(`/mosques/${mosqueId}/members/${userId}`)
  },
}
