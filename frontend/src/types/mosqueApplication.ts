export type MosqueApplicationStatus = 'Menunggu Verifikasi' | 'Disetujui' | 'Ditolak'

/** Metadata berkas bukti kepengurusan (isi berkas dikirim ke server, bukan disimpan di sini). */
export type ProofFileInfo = {
  name: string
  size: number
  type: string
}

export type MosqueApplicationInput = {
  mosqueName: string
  address: string
  city: string
  chairmanName: string
  phone: string
  note: string
  proof: ProofFileInfo
  proofFile?: File
}

export type MosqueApplication = MosqueApplicationInput & {
  id: string
  status: MosqueApplicationStatus
  /** Waktu pengajuan (ISO datetime). */
  submittedAt: string
  rejectionReason?: string
}
