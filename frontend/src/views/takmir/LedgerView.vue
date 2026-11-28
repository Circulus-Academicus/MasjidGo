<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import {
  BookOpen,
  Eye,
  EyeOff,
  Download,
  Upload,
  Share2,
  RotateCcw,
  Shield,
  TrendingUp,
  TrendingDown,
  Scale,
  Calendar,
  X,
  FileSpreadsheet,
} from 'lucide-vue-next'
import TakmirLayout from '@/layouts/TakmirLayout.vue'
import ExcelDiagnosticModal from '@/components/ExcelDiagnosticModal.vue'
import { ledgerService } from '@/services/ledgerService'
import { useAuthStore } from '@/stores/auth'
import { formatRupiah, formatDateIndo } from '@/utils/format'
import { ApiClientError } from '@/services/api'
import type { LedgerEntry, LedgerSummary, ExcelRowError } from '@/types'

const authStore = useAuthStore()

const isBalanceVisible = ref(false)
const summary = ref<LedgerSummary>({ total_in: 0, total_out: 0, balance: 0 })
const entries = ref<LedgerEntry[]>([])
const isLoading = ref(true)

// File Import
const fileInputRef = ref<HTMLInputElement | null>(null)
const isImporting = ref(false)

// Diagnostic Modal for HTTP 422 EXCEL_VALIDATION_ERROR
const isDiagnosticModalOpen = ref(false)
const excelErrors = ref<ExcelRowError[]>([])
const diagnosticMessage = ref('')

// Reversal Modal
const isReversalModalOpen = ref(false)
const selectedEntryForReversal = ref<LedgerEntry | null>(null)
const reversalNote = ref('')
const isSubmittingReversal = ref(false)

const netSurplus = computed(() => {
  return summary.value.total_in - summary.value.total_out
})

async function loadLedger() {
  if (!authStore.activeMosqueId) {
    isLoading.value = false
    return
  }
  try {
    isLoading.value = true
    const res = await ledgerService.listEntries(authStore.activeMosqueId)
    entries.value = Array.isArray(res?.entries) ? res.entries : []
    summary.value = res?.summary || { total_in: 0, total_out: 0, balance: 0 }
  } catch (err) {
    console.warn(err)
  } finally {
    isLoading.value = false
  }
}

async function handleDownloadTemplate() {
  if (!authStore.activeMosqueId) return
  try {
    const blob = await ledgerService.downloadTemplate(authStore.activeMosqueId)
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = 'Template_Buku_Kas_MasjidGo.xlsx'
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    window.URL.revokeObjectURL(url)
  } catch {
    alert('Gagal mengunduh template Excel.')
  }
}

function triggerImport() {
  fileInputRef.value?.click()
}

async function handleFileChange(event: Event) {
  const target = event.target as HTMLInputElement
  if (!target.files || !target.files[0] || !authStore.activeMosqueId) return

  const file = target.files[0]
  try {
    isImporting.value = true
    await ledgerService.importLedger(authStore.activeMosqueId, file)
    alert('Data buku kas Excel berhasil diimpor!')
    await loadLedger()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      if (err.status === 422 && Array.isArray(err.details)) {
        excelErrors.value = err.details as ExcelRowError[]
        diagnosticMessage.value = err.message
        isDiagnosticModalOpen.value = true
      } else {
        alert(err.message)
      }
    } else {
      alert('Gagal mengimpor berkas Excel.')
    }
  } finally {
    isImporting.value = false
    if (fileInputRef.value) fileInputRef.value.value = ''
  }
}

async function handleExportAndShare() {
  if (!authStore.activeMosqueId) return
  try {
    const report = await ledgerService.getReports(authStore.activeMosqueId)
    const shareText = `Laporan Kas Masjid: Total Masuk ${formatRupiah(report.summary.total_in)}, Total Keluar ${formatRupiah(report.summary.total_out)}, Saldo Bersih ${formatRupiah(report.summary.balance)}.`

    if (navigator.share) {
      await navigator.share({
        title: 'Laporan Kas MasjidGo ISAK 35',
        text: shareText,
        url: window.location.href,
      })
    } else {
      await navigator.clipboard.writeText(shareText)
      alert('Ringkasan laporan kas telah disalin ke papan klip!')
    }
  } catch (err) {
    console.warn(err)
  }
}

function openReversalModal(entry: LedgerEntry) {
  selectedEntryForReversal.value = entry
  reversalNote.value = `Pembalik atas transaksi tanggal ${formatDateIndo(entry.entry_date)}: ${entry.note}`
  isReversalModalOpen.value = true
}

async function handleConfirmReversal() {
  if (!authStore.activeMosqueId || !selectedEntryForReversal.value || !reversalNote.value.trim()) {
    alert('Alasan pembalik transaksi wajib diisi.')
    return
  }
  try {
    isSubmittingReversal.value = true
    await ledgerService.createReversal(
      authStore.activeMosqueId,
      selectedEntryForReversal.value.id,
      reversalNote.value.trim()
    )
    isReversalModalOpen.value = false
    alert('Transaksi pembalik (reversal) berhasil dibukukan!')
    await loadLedger()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      alert(err.message)
    } else {
      alert('Gagal memproses transaksi pembalik.')
    }
  } finally {
    isSubmittingReversal.value = false
  }
}

onMounted(() => {
  loadLedger()
})

watch(
  () => authStore.activeMosqueId,
  () => {
    loadLedger()
  }
)
</script>

<template>
  <TakmirLayout>
    <div class="space-y-6">
      <!-- Hidden File Input for Excel Import -->
      <input
        ref="fileInputRef"
        type="file"
        accept=".xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
        @change="handleFileChange"
        class="hidden"
      />

      <!-- Title & Badges Header -->
      <div class="flex flex-col md:flex-row md:items-center justify-between gap-4 pb-4 border-b border-line">
        <div>
          <div class="flex items-center gap-2 mb-1">
            <span class="text-xs font-bold px-2 py-0.5 rounded-full bg-slate-900 text-white">
              Privat : Hanya Pengurus
            </span>
            <span class="text-xs font-semibold px-2 py-0.5 rounded-full bg-emerald-50 text-primary-800 border border-primary-200">
              Standar PSAK / ISAK 35
            </span>
          </div>
          <h2 class="text-xl font-black text-content-primary">
            Buku Kas Internal Masjid (Append-Only)
          </h2>
          <p class="text-xs text-content-secondary mt-0.5">
            Sistem pencatatan mutasi kas tanpa manipulasi riwayat. Koreksi saldo dilakukan melalui transaksi pembalik (reversal).
          </p>
        </div>

        <!-- Action Bar -->
        <div class="flex flex-wrap items-center gap-2">
          <!-- Unduh Template Excel -->
          <button
            type="button"
            @click="handleDownloadTemplate"
            class="px-3.5 py-2 rounded-xl border border-line bg-surface hover:bg-slate-50 text-xs font-bold text-content-primary flex items-center gap-1.5 transition shadow-sm"
          >
            <Download class="w-3.5 h-3.5 text-primary-700" />
            <span>Unduh Template (.xlsx)</span>
          </button>

          <!-- Impor Excel -->
          <button
            type="button"
            @click="triggerImport"
            :disabled="isImporting"
            class="px-3.5 py-2 rounded-xl border border-emerald-300 bg-emerald-50 hover:bg-emerald-100 text-xs font-bold text-primary-900 flex items-center gap-1.5 transition shadow-sm disabled:opacity-50"
          >
            <Upload class="w-3.5 h-3.5 text-primary-700" :class="{ 'animate-bounce': isImporting }" />
            <span>{{ isImporting ? 'Mengimpor...' : 'Impor Excel (.xlsx)' }}</span>
          </button>

          <!-- Ekspor & Bagikan Laporan -->
          <button
            type="button"
            @click="handleExportAndShare"
            class="px-3.5 py-2 rounded-xl bg-primary-700 hover:bg-primary-800 text-white text-xs font-bold flex items-center gap-1.5 transition shadow-sm"
          >
            <Share2 class="w-3.5 h-3.5" />
            <span>Ekspor & Bagikan Laporan</span>
          </button>
        </div>
      </div>

      <!-- 4 Summary Cards Sejajar -->
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <!-- Card 1: Saldo Terkini with Eye Sensor -->
        <div class="bg-surface border border-line rounded-2xl p-5 shadow-card flex flex-col justify-between">
          <div class="flex items-center justify-between text-xs text-content-secondary">
            <span class="font-bold uppercase tracking-wider">Saldo Terkini</span>
            <button
              type="button"
              @click="isBalanceVisible = !isBalanceVisible"
              class="p-1 rounded text-content-secondary hover:text-content-primary"
              :aria-label="isBalanceVisible ? 'Sensor Saldo' : 'Tampilkan Saldo'"
            >
              <EyeOff v-if="isBalanceVisible" class="w-4 h-4" />
              <Eye v-else class="w-4 h-4" />
            </button>
          </div>
          <div class="mt-3">
            <span v-if="isBalanceVisible" class="text-2xl font-black text-content-primary tabular-nums">
              {{ formatRupiah(summary.balance) }}
            </span>
            <span v-else class="text-2xl font-mono font-bold text-content-muted tracking-widest">
              Rp &bull;&bull;&bull;&bull;&bull;&bull;&bull;&bull;
            </span>
            <span class="block text-[10px] text-content-muted mt-1">Saldo mutasi akumulatif</span>
          </div>
        </div>

        <!-- Card 2: Pemasukan Bulan Ini -->
        <div class="bg-surface border border-line rounded-2xl p-5 shadow-card flex flex-col justify-between">
          <div class="flex items-center justify-between text-xs text-semantic-success">
            <span class="font-bold uppercase tracking-wider text-content-secondary">Pemasukan</span>
            <TrendingUp class="w-4 h-4" />
          </div>
          <div class="mt-3">
            <span class="text-2xl font-black text-semantic-success tabular-nums">
              {{ formatRupiah(summary.total_in) }}
            </span>
            <span class="block text-[10px] text-content-muted mt-1">Donasi & tromol masjid</span>
          </div>
        </div>

        <!-- Card 3: Pengeluaran Bulan Ini -->
        <div class="bg-surface border border-line rounded-2xl p-5 shadow-card flex flex-col justify-between">
          <div class="flex items-center justify-between text-xs text-semantic-danger">
            <span class="font-bold uppercase tracking-wider text-content-secondary">Pengeluaran</span>
            <TrendingDown class="w-4 h-4" />
          </div>
          <div class="mt-3">
            <span class="text-2xl font-black text-semantic-danger tabular-nums">
              {{ formatRupiah(summary.total_out) }}
            </span>
            <span class="block text-[10px] text-content-muted mt-1">Operasional & kegiatan</span>
          </div>
        </div>

        <!-- Card 4: Surplus Kas Bersih -->
        <div class="bg-surface border border-line rounded-2xl p-5 shadow-card flex flex-col justify-between">
          <div class="flex items-center justify-between text-xs text-primary-700">
            <span class="font-bold uppercase tracking-wider text-content-secondary">Surplus Bersih</span>
            <Scale class="w-4 h-4" />
          </div>
          <div class="mt-3">
            <span
              :class="[
                'text-2xl font-black tabular-nums',
                netSurplus >= 0 ? 'text-primary-700' : 'text-semantic-danger',
              ]"
            >
              {{ formatRupiah(netSurplus) }}
            </span>
            <span class="block text-[10px] text-content-muted mt-1">Sesuai format ISAK 35</span>
          </div>
        </div>
      </div>

      <!-- Append-Only Mutations Table -->
      <div class="bg-surface border border-line rounded-2xl overflow-hidden shadow-card">
        <div class="p-4 border-b border-line flex items-center justify-between bg-slate-50">
          <div class="flex items-center gap-2">
            <BookOpen class="w-4 h-4 text-primary-700" />
            <h3 class="text-xs font-bold uppercase tracking-wider text-content-primary">
              Buku Mutasi Transaksi (Append-Only)
            </h3>
          </div>
          <span class="text-[11px] text-content-muted">
            Total {{ entries.length }} baris tercatat
          </span>
        </div>

        <div class="overflow-x-auto">
          <table class="w-full text-left text-xs border-collapse">
            <thead class="bg-slate-50 border-b border-line text-content-secondary">
              <tr>
                <th class="py-3 px-4 font-semibold">Tanggal Mutasi</th>
                <th class="py-3 px-4 font-semibold">Jenis (Arah)</th>
                <th class="py-3 px-4 font-semibold">Sumber Dana</th>
                <th class="py-3 px-4 font-semibold">Uraian / Keterangan</th>
                <th class="py-3 px-4 font-semibold text-right">Nominal (Rp)</th>
                <th class="py-3 px-4 font-semibold text-center w-36">Tindakan Audit</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-line text-content-primary">
              <tr v-if="isLoading">
                <td colspan="6" class="py-8 text-center text-content-muted">
                  Memuat data buku kas...
                </td>
              </tr>
              <tr v-else-if="entries.length === 0">
                <td colspan="6" class="py-12 text-center text-content-secondary">
                  Belum ada mutasi kas. Gunakan tombol "Unduh Template (.xlsx)" dan "Impor Excel" di atas untuk menambahkan catatan.
                </td>
              </tr>
              <tr
                v-for="e in entries"
                :key="e.id"
                class="hover:bg-slate-50/80 transition"
              >
                <!-- Tanggal Mutasi -->
                <td class="py-3 px-4 font-medium text-slate-700 tabular-nums whitespace-nowrap">
                  {{ formatDateIndo(e.entry_date) }}
                </td>

                <!-- Arah -->
                <td class="py-3 px-4">
                  <span
                    :class="[
                      'px-2 py-0.5 rounded text-[10px] font-bold uppercase',
                      e.direction === 'in'
                        ? 'bg-emerald-100 text-emerald-800'
                        : 'bg-red-100 text-red-800',
                    ]"
                  >
                    {{ e.direction === 'in' ? 'Masuk' : 'Keluar' }}
                  </span>
                </td>

                <!-- Sumber -->
                <td class="py-3 px-4 font-semibold uppercase text-content-secondary text-[11px]">
                  {{ e.source }}
                </td>

                <!-- Keterangan -->
                <td class="py-3 px-4 text-content-primary max-w-xs truncate">
                  {{ e.note }}
                  <span
                    v-if="e.reverses_id"
                    class="block text-[10px] text-purple-700 font-mono"
                  >
                    (Pembalik atas ID: {{ e.reverses_id.substring(0, 8) }})
                  </span>
                </td>

                <!-- Nominal -->
                <td
                  :class="[
                    'py-3 px-4 text-right font-black tabular-nums whitespace-nowrap',
                    e.direction === 'in' ? 'text-semantic-success' : 'text-semantic-danger',
                  ]"
                >
                  {{ e.direction === 'in' ? '+' : '-' }} {{ formatRupiah(e.amount) }}
                </td>

                <!-- Tindakan: STRICTLY ONLY REVERSAL -->
                <td class="py-3 px-4 text-center">
                  <button
                    v-if="!e.reverses_id"
                    type="button"
                    @click="openReversalModal(e)"
                    class="px-2.5 py-1 rounded bg-slate-100 hover:bg-red-50 hover:text-semantic-danger border border-line text-[11px] font-bold text-content-secondary transition flex items-center justify-center gap-1 mx-auto"
                    title="Buat Transaksi Pembalik"
                  >
                    <RotateCcw class="w-3 h-3" />
                    <span>Balik (Reversal)</span>
                  </button>
                  <span v-else class="text-[10px] text-content-muted font-medium italic">
                    Telah Dibalik
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Reversal Confirmation Modal -->
    <div
      v-if="isReversalModalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60"
      role="dialog"
      aria-modal="true"
    >
      <div class="bg-surface rounded-2xl border border-line max-w-md w-full p-6 shadow-2xl">
        <div class="flex items-center justify-between pb-3 border-b border-line mb-4">
          <h3 class="text-sm font-bold text-content-primary">Buat Transaksi Pembalik (Reversal)</h3>
          <button
            type="button"
            @click="isReversalModalOpen = false"
            class="p-1 rounded text-content-secondary hover:text-content-primary"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <div class="space-y-3.5">
          <div class="p-3 bg-red-50 border border-red-200 rounded-xl text-xs text-red-950">
            <p class="font-bold">Ketentuan Append-Only ISAK 35:</p>
            <p class="mt-0.5">
              Transaksi tidak dapat dihapus atau diedit. Sistem akan menerbitkan entri pembalik dengan nilai berlawanan secara otomatis.
            </p>
          </div>

          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">
              Alasan Koreksi / Pembalik (Wajib Diisi)
            </label>
            <textarea
              v-model="reversalNote"
              rows="3"
              placeholder="Jelaskan alasan kekeliruan pencatatan..."
              class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page"
            ></textarea>
          </div>

          <div class="pt-3 flex justify-end gap-2">
            <button
              type="button"
              @click="isReversalModalOpen = false"
              class="px-4 py-2 border border-line rounded-xl text-xs font-semibold text-content-secondary hover:bg-slate-50"
            >
              Batal
            </button>
            <button
              type="button"
              @click="handleConfirmReversal"
              :disabled="isSubmittingReversal || !reversalNote.trim()"
              class="px-5 py-2 bg-semantic-danger hover:bg-red-700 text-white font-bold text-xs rounded-xl shadow transition disabled:opacity-50"
            >
              {{ isSubmittingReversal ? 'Membukukan...' : 'Konfirmasi Pembalik' }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Excel 422 Diagnostic Error Modal -->
    <ExcelDiagnosticModal
      :is-open="isDiagnosticModalOpen"
      :errors="excelErrors"
      :message="diagnosticMessage"
      @close="isDiagnosticModalOpen = false"
    />
  </TakmirLayout>
</template>
