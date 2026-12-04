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
  lat: number
  lng: number
  chairmanName: string
  phone: string
  note: string
  proof: ProofFileInfo
  /** Berkas asli untuk diunggah; tidak disimpan di localStorage. */
  proofFile?: File
}

export type MosqueApplication = Omit<MosqueApplicationInput, 'proofFile'> & {
  id: string
  status: MosqueApplicationStatus
  /** Waktu pengajuan (ISO datetime). */
  submittedAt: string
  rejectionReason?: string
}
