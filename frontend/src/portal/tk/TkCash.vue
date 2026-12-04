<script setup lang="ts">
import { computed, reactive, ref } from 'vue'

import { usePortalIdentity } from '../identity'
import {
  addLedger,
  addLedgerEntries,
  correctEntry,
  importLedgerFile,
  ledgerSummary,
  ledgerView,
  notify,
  tk,
  type LedgerEntry,
} from '../tkStore'
import { downloadBlob, fmtDate, isValidISO, rupiah, todayISO, toAmount } from './format'
import { describe, mapImport, reportRows, templateRows, type ImportRow } from './ledgerIO'
import TkBtn from './TkBtn.vue'
import TkCard from './TkCard.vue'
import TkField from './TkField.vue'
import TkIcon from './TkIcon.vue'
import TkModal from './TkModal.vue'
import TkPill from './TkPill.vue'
import { buildXlsx, parseCsv, parseXlsx } from './xlsx'

const me = usePortalIdentity()

const XLSX = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
const PAGE_SIZE = 4
const heads = ['Tanggal', 'Transaksi', 'Catatan', 'Status', 'Nominal', 'Saldo', 'Aksi']

const page = ref(1)
const pages = computed(() => Math.max(1, Math.ceil(ledgerView.value.length / PAGE_SIZE)))
const rows = computed(() =>
  ledgerView.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE),
)
const range = computed(() => {
  const total = ledgerView.value.length
  return total
    ? `${(page.value - 1) * PAGE_SIZE + 1}–${Math.min(page.value * PAGE_SIZE, total)} dari ${total} transaksi`
    : 'Belum ada transaksi'
})

const tone = (e: LedgerEntry) =>
  e.kind === 'Keluar' ? 'red' : e.kind === 'Koreksi' ? 'orange' : 'green'
const icon = (e: LedgerEntry) =>
  e.kind === 'Keluar' ? 'arrow' : e.kind === 'Koreksi' ? 'alert' : 'check'
const label = (e: LedgerEntry) => (e.kind === 'Online' ? 'Masuk' : e.kind)
function whyNoCorrect(e: LedgerEntry): string {
  if (tk.offline) return 'Tidak tersedia saat offline'
  if (e.auto) return 'Entri otomatis dari sistem tidak dapat diubah'
  if (e.kind === 'Koreksi') return 'Entri koreksi tidak dapat dikoreksi lagi'
  if (e.corrected) return 'Entri ini sudah dikoreksi'
  return ''
}

/* ---- Tambah mutasi ---- */
const addOpen = ref(false)
const add = reactive({
  kind: 'Masuk' as 'Masuk' | 'Keluar',
  amount: '',
  date: todayISO(),
  title: '',
  note: '',
  file: '',
})
const addErr = reactive<Record<string, string>>({})
function openAdd() {
  Object.keys(addErr).forEach((k) => delete addErr[k])
  Object.assign(add, { kind: 'Masuk', amount: '', date: todayISO(), title: '', note: '', file: '' })
  addOpen.value = true
}
const saving = ref(false)
async function saveAdd() {
  Object.keys(addErr).forEach((k) => delete addErr[k])
  const amount = toAmount(add.amount)
  if (amount <= 0) addErr.amount = 'Nominal harus lebih dari 0.'
  if (!isValidISO(add.date)) addErr.date = 'Tanggal tidak valid.'
  if (!add.title.trim()) addErr.title = 'Keterangan transaksi wajib diisi.'
  if (!add.note.trim()) addErr.note = 'Catatan wajib diisi.'
  if (Object.keys(addErr).length || saving.value) return
  saving.value = true
  const res = await addLedger({
    date: add.date,
    title: add.title.trim(),
    note: add.note.trim(),
    kind: add.kind,
    amount,
    attachment: add.file || undefined,
  })
  saving.value = false
  if (!res.ok) {
    addErr.amount = res.message || 'Gagal menyimpan mutasi kas.'
    return
  }
  addOpen.value = false
  page.value = 1
  notify(
    `${add.kind === 'Masuk' ? 'Kas masuk' : 'Kas keluar'} ${rupiah(amount)} tercatat di Buku Kas.`,
  )
}

/* ---- Koreksi ---- */
const correcting = ref<LedgerEntry | null>(null)
const correctNote = ref('')
function openCorrect(e: LedgerEntry) {
  if (whyNoCorrect(e)) return
  correcting.value = e
  correctNote.value = ''
}
async function confirmCorrect() {
  if (!correcting.value || !correctNote.value.trim()) return
  const res = await correctEntry(correcting.value.id, correctNote.value)
  correcting.value = null
  if (res.ok) {
    page.value = 1
    notify('Koreksi dibuat. Entri pembalik ditambahkan, entri asal tetap tersimpan.')
  } else {
    notify(res.message || 'Gagal membuat entri koreksi.')
  }
}

/* ---- Unduh template ---- */
function downloadTemplate() {
  downloadBlob(
    buildXlsx('Buku_Kas', templateRows(), [0], [16, 14, 18, 40]),
    'template-mutasi-kas.xlsx',
    XLSX,
  )
  notify('Template template-mutasi-kas.xlsx diunduh. Isi lalu unggah lewat Impor Excel.')
}

/* ---- Impor ---- */
const importOpen = ref(false)
const importName = ref('')
const importFileObj = ref<File | null>(null)
const importRows = ref<ImportRow[]>([])
const importError = ref('')
const valid = computed(() => importRows.value.filter((r) => r.entry))
const invalid = computed(() => importRows.value.filter((r) => r.error))
function openImport() {
  importName.value = ''
  importFileObj.value = null
  importRows.value = []
  importError.value = ''
  importOpen.value = true
}
async function onFile(ev: Event) {
  const file = (ev.target as HTMLInputElement).files?.[0]
  if (!file) return
  importName.value = file.name
  importFileObj.value = file
  importError.value = ''
  importRows.value = []
  try {
    const isCsv = /\.csv$/i.test(file.name)
    const table = isCsv ? parseCsv(await file.text()) : await parseXlsx(await file.arrayBuffer())
    importRows.value = mapImport(table)
    if (!importRows.value.length)
      importError.value = 'Tidak ada baris data. Pastikan file memakai format template.'
  } catch {
    importError.value = 'File tidak bisa dibaca. Gunakan file .xlsx atau .csv sesuai template.'
  }
}
async function confirmImport() {
  const okEntries = valid.value.map((r) => r.entry).filter((e): e is NonNullable<typeof e> => !!e)
  if (!okEntries.length) return
  const isXlsx = importFileObj.value && /\.xlsx$/i.test(importFileObj.value.name)
  const res = isXlsx
    ? await importLedgerFile(importFileObj.value!)
    : await addLedgerEntries(okEntries)
  if (!res.ok) {
    importError.value = res.message || 'Gagal mengimpor mutasi kas.'
    return
  }
  importOpen.value = false
  page.value = 1
  notify(
    `${okEntries.length} mutasi berhasil diimpor${invalid.value.length ? `, ${invalid.value.length} baris dilewati` : ''}.`,
  )
}

/* ---- Ekspor ---- */
const exportOpen = ref(false)
function exportXlsx() {
  downloadBlob(
    buildXlsx(
      'Buku Kas',
      reportRows(ledgerView.value, ledgerSummary.value, me.mosqueName.value),
      [0, 3],
      [14, 30, 36, 16, 14, 14, 16],
    ),
    'buku-kas-masjid.xlsx',
    XLSX,
  )
  exportOpen.value = false
  notify('Laporan buku-kas-masjid.xlsx diunduh.')
}
function exportPrint() {
  exportOpen.value = false
  setTimeout(() => window.print(), 50)
}
const printRows = computed(() => [...ledgerView.value].reverse())
</script>

<template>
  <div class="cash-heading">
    <div>
      <div class="cash-badges">
        <TkPill tone="gray" icon="lock">Privat: Hanya Pengurus</TkPill
        ><TkPill tone="green">Standar PSAK / ISAK 35</TkPill>
      </div>
      <h1>Buku Kas Internal Masjid</h1>
      <p>
        Sistem pencatatan mutasi kas tanpa manipulasi riwayat. Koreksi dilakukan melalui transaksi
        pembalik.
      </p>
    </div>
    <div class="cash-actions">
      <TkBtn variant="outline" icon="download" @click="downloadTemplate"
        >Unduh Template (.xlsx)</TkBtn
      >
      <TkBtn
        variant="outline"
        icon="upload"
        :disabled="tk.offline"
        :title="tk.offline ? 'Tidak tersedia saat offline' : ''"
        @click="openImport"
        >Impor Excel (.xlsx)</TkBtn
      >
      <TkBtn icon="file" @click="exportOpen = true">Ekspor Laporan</TkBtn>
    </div>
  </div>

  <div class="cash-summary four">
    <TkCard
      ><span>Saldo terkini</span>
      <h2>{{ rupiah(ledgerSummary.balance) }}</h2>
      <p>Saldo mutasi akumulatif</p></TkCard
    >
    <TkCard
      ><span>Pemasukan</span>
      <h2 class="positive">{{ rupiah(ledgerSummary.income) }}</h2>
      <p>Donasi &amp; tromol masjid</p></TkCard
    >
    <TkCard
      ><span>Pengeluaran</span>
      <h2 class="negative">{{ rupiah(ledgerSummary.expense) }}</h2>
      <p>Operasional &amp; kegiatan</p></TkCard
    >
    <TkCard
      ><span>Surplus bersih</span>
      <h2 :class="ledgerSummary.surplus >= 0 ? 'positive' : 'negative'">
        {{ rupiah(ledgerSummary.surplus) }}
      </h2>
      <p>Sesuai format ISAK 35</p></TkCard
    >
  </div>

  <TkCard class="table-card">
    <div class="table-title">
      <div>
        <h2><TkIcon name="wallet" :size="17" /> Buku Mutasi Transaksi (Append-Only)</h2>
        <p>Seluruh transaksi tercatat permanen</p>
      </div>
      <TkBtn
        variant="outline"
        icon="plus"
        :disabled="tk.offline"
        :title="tk.offline ? 'Tidak tersedia saat offline' : ''"
        @click="openAdd"
        >Tambah mutasi</TkBtn
      >
    </div>
    <div class="desktop-table">
      <table>
        <thead>
          <tr>
            <th v-for="h in heads" :key="h">{{ h }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="e in rows" :key="e.id">
            <td>{{ fmtDate(e.date) }}</td>
            <td>
              {{ e.title }}
              <small v-if="e.auto" class="auto-label">Otomatis · tidak dapat diubah</small>
              <small v-else-if="e.corrected" class="auto-label">Sudah dikoreksi</small>
              <small v-if="e.attachment" class="auto-label">Lampiran: {{ e.attachment }}</small>
            </td>
            <td>{{ e.note }}</td>
            <td>
              <TkPill :tone="tone(e)" :icon="icon(e)">{{ label(e) }}</TkPill>
            </td>
            <td class="money">{{ rupiah(e.amount) }}</td>
            <td class="money">{{ rupiah(e.balance) }}</td>
            <td>
              <button
                class="text-button"
                :disabled="!!whyNoCorrect(e)"
                :title="whyNoCorrect(e)"
                @click="openCorrect(e)"
              >
                Koreksi
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div class="mobile-transactions">
      <div v-for="e in rows" :key="e.id" class="transaction">
        <div>
          <b>{{ e.title }}</b
          ><span>{{ fmtDate(e.date) }} · {{ e.note }}</span>
        </div>
        <div>
          <strong :class="{ positive: e.sign === 1 }"
            >{{ e.sign === 1 ? '+' : '−' }} {{ rupiah(e.amount) }}</strong
          >
          <button :disabled="!!whyNoCorrect(e)" :title="whyNoCorrect(e)" @click="openCorrect(e)">
            Koreksi
          </button>
        </div>
      </div>
    </div>
    <div class="pagination">
      <span>{{ range }}</span>
      <div>
        <TkBtn variant="ghost" :disabled="page <= 1" @click="page--">Sebelumnya</TkBtn>
        <TkBtn variant="outline" :disabled="page >= pages" @click="page++">Berikutnya</TkBtn>
      </div>
    </div>
  </TkCard>

  <!-- Tambah mutasi -->
  <TkModal
    :open="addOpen"
    title="Tambah mutasi kas"
    description="Transaksi yang sudah dicatat tidak bisa diedit atau dihapus. Perbaikan hanya lewat Koreksi."
    icon="wallet"
    @close="addOpen = false"
  >
    <div class="form-grid single">
      <TkField label="Jenis">
        <select v-model="add.kind">
          <option value="Masuk">Kas masuk (tromol)</option>
          <option value="Keluar">Kas keluar (belanja)</option>
        </select>
      </TkField>
      <TkField label="Nominal (Rp)" :error="addErr.amount"
        ><input v-model="add.amount" inputmode="numeric" placeholder="Contoh: 250000"
      /></TkField>
      <TkField label="Tanggal" :error="addErr.date"
        ><input v-model="add.date" type="date"
      /></TkField>
      <TkField label="Keterangan transaksi" :error="addErr.title"
        ><input v-model="add.title" placeholder="Contoh: Tromol Jumat"
      /></TkField>
      <TkField label="Catatan (wajib)" :error="addErr.note"
        ><input v-model="add.note" placeholder="Contoh: Penerimaan pekan ke-4"
      /></TkField>
      <TkField
        label="Lampiran nota (opsional)"
        hint="Foto atau PDF nota. Hanya nama file yang disimpan pada versi demo ini."
      >
        <input
          type="file"
          accept="image/*,.pdf"
          @change="add.file = ($event.target as HTMLInputElement).files?.[0]?.name ?? ''"
        />
      </TkField>
    </div>
    <template #footer>
      <TkBtn variant="outline" @click="addOpen = false">Batal</TkBtn>
      <TkBtn icon="check" @click="saveAdd">Simpan mutasi</TkBtn>
    </template>
  </TkModal>

  <!-- Koreksi -->
  <TkModal :open="!!correcting" title="Koreksi transaksi ini?" danger @close="correcting = null">
    <p class="modal-note">
      Entri asal <b>{{ correcting?.title }}</b> ({{ correcting ? rupiah(correcting.amount) : '' }})
      tidak akan dihapus. Sistem membuat entri pembalik berlabel “Koreksi” agar jejak kas tetap
      utuh.
    </p>
    <div class="form-grid single">
      <TkField label="Catatan koreksi (wajib)">
        <textarea v-model="correctNote" placeholder="Contoh: Nominal pada nota tidak sesuai" />
      </TkField>
    </div>
    <template #footer>
      <TkBtn variant="outline" @click="correcting = null">Batal</TkBtn>
      <TkBtn variant="danger" :disabled="!correctNote.trim()" @click="confirmCorrect"
        >Buat koreksi</TkBtn
      >
    </template>
  </TkModal>

  <!-- Impor Excel -->
  <TkModal
    :open="importOpen"
    title="Impor mutasi dari Excel"
    description="Gunakan format template. Hanya baris yang valid yang diimpor."
    icon="upload"
    @close="importOpen = false"
  >
    <div class="form-grid single">
      <TkField label="Pilih file (.xlsx atau .csv)"
        ><input type="file" accept=".xlsx,.csv" @change="onFile"
      /></TkField>
    </div>
    <p v-if="importError" class="field-error" role="alert">{{ importError }}</p>
    <div v-if="importRows.length" class="import-preview">
      <p>
        <b>{{ importName }}</b
        >: {{ valid.length }} baris valid, {{ invalid.length }} baris bermasalah.
      </p>
      <ul>
        <li v-for="r in valid.slice(0, 5)" :key="r.line" class="ok">
          Baris {{ r.line }}: {{ r.entry ? describe(r.entry) : '' }}
        </li>
        <li v-if="valid.length > 5" class="ok">…dan {{ valid.length - 5 }} baris valid lainnya</li>
        <li v-for="r in invalid" :key="r.line" class="bad">Baris {{ r.line }}: {{ r.error }}</li>
      </ul>
    </div>
    <template #footer>
      <TkBtn variant="outline" @click="importOpen = false">Batal</TkBtn>
      <TkBtn icon="check" :disabled="!valid.length" @click="confirmImport"
        >Impor {{ valid.length || '' }} mutasi</TkBtn
      >
    </template>
  </TkModal>

  <!-- Ekspor -->
  <TkModal
    :open="exportOpen"
    title="Ekspor laporan kas"
    description="Laporan memuat seluruh mutasi, saldo berjalan, dan ringkasan."
    icon="file"
    @close="exportOpen = false"
  >
    <div class="export-options">
      <button @click="exportXlsx">
        <TkIcon name="download" /><span
          ><b>Unduh Excel (.xlsx)</b><small>Untuk diolah atau diarsipkan</small></span
        >
      </button>
      <button @click="exportPrint">
        <TkIcon name="file" /><span
          ><b>Cetak / simpan PDF</b><small>Membuka dialog cetak browser</small></span
        >
      </button>
    </div>
    <template #footer><TkBtn variant="outline" @click="exportOpen = false">Tutup</TkBtn></template>
  </TkModal>

  <!-- Tampilan khusus cetak -->
  <div class="tk-print" aria-hidden="true">
    <h1>Buku Kas Internal Masjid</h1>
    <p>{{ me.mosqueName.value }} · Saldo terkini {{ rupiah(ledgerSummary.balance) }}</p>
    <table>
      <thead>
        <tr>
          <th>Tanggal</th>
          <th>Transaksi</th>
          <th>Catatan</th>
          <th>Jenis</th>
          <th>Nominal</th>
          <th>Saldo</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="e in printRows" :key="e.id">
          <td>{{ fmtDate(e.date) }}</td>
          <td>{{ e.title }}</td>
          <td>{{ e.note }}</td>
          <td>{{ label(e) }}</td>
          <td>{{ e.sign === 1 ? '+' : '−' }} {{ rupiah(e.amount) }}</td>
          <td>{{ rupiah(e.balance) }}</td>
        </tr>
      </tbody>
    </table>
    <p>
      Pemasukan {{ rupiah(ledgerSummary.income) }} · Pengeluaran
      {{ rupiah(ledgerSummary.expense) }} · Surplus {{ rupiah(ledgerSummary.surplus) }}
    </p>
  </div>
</template>
