import { api } from './api'
import type {
  LedgerEntry,
  LedgerSummary,
  ImportLedgerResponse,
} from '@/types'

export interface LedgerListResult {
  entries: LedgerEntry[]
  summary: LedgerSummary
}

export interface LedgerReportResult {
  period: string
  date?: string
  format: string
  summary: LedgerSummary
  entries: LedgerEntry[]
}

export const ledgerService = {
  async downloadTemplate(mosqueId: string): Promise<Blob> {
    return api.get<Blob>(`/mosques/${mosqueId}/ledger/template`)
  },

  async importLedger(mosqueId: string, file: File): Promise<ImportLedgerResponse> {
    const formData = new FormData()
    formData.append('file', file)

    return api.post<ImportLedgerResponse>(`/mosques/${mosqueId}/ledger/import`, formData)
  },

  listEntries(
    mosqueId: string,
    params?: { start_date?: string; end_date?: string; limit?: number; offset?: number }
  ): Promise<LedgerListResult> {
    return api.get<LedgerListResult>(`/mosques/${mosqueId}/ledger`, {
      params: params as Record<string, string | number | boolean | undefined>,
    })
  },

  createReversal(mosqueId: string, entryId: string, note: string): Promise<LedgerEntry> {
    return api.post<LedgerEntry>(`/mosques/${mosqueId}/ledger/${entryId}/reversal`, { note })
  },

  getReports(
    mosqueId: string,
    params?: { period?: string; date?: string; format?: string }
  ): Promise<LedgerReportResult> {
    return api.get<LedgerReportResult>(`/mosques/${mosqueId}/reports`, {
      params: params as Record<string, string | number | boolean | undefined>,
    })
  },
}
