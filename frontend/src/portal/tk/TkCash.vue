<script setup lang="ts">
import TkIcon from './TkIcon.vue'
import TkCard from './TkCard.vue'
import TkBtn from './TkBtn.vue'
import TkPill from './TkPill.vue'
import { tk } from '../tkStore'

const rows = [
  ['22 Mei 2025', 'Donasi online', 'Hamba Allah', 'Masuk', 'Rp 250.000', 'Rp 18.750.000'],
  ['21 Mei 2025', 'Belanja kebersihan', 'Nota #K-104', 'Keluar', 'Rp 425.000', 'Rp 18.500.000'],
  [
    '19 Mei 2025',
    'Tromol Jumat',
    'Penerimaan pekan ke-3',
    'Masuk',
    'Rp 3.850.000',
    'Rp 18.925.000',
  ],
  ['17 Mei 2025', 'Koreksi', 'Pembalik belanja konsumsi', 'Koreksi', 'Rp 150.000', 'Rp 15.075.000'],
]
const heads = ['Tanggal', 'Transaksi', 'Catatan', 'Status', 'Nominal', 'Saldo', 'Aksi']
const tone = (v: string) => (v === 'Masuk' ? 'green' : v === 'Keluar' ? 'red' : 'orange')
const ic = (v: string) => (v === 'Masuk' ? 'check' : v === 'Keluar' ? 'arrow' : 'alert')
const correct = () => {
  if (!tk.offline) {
    tk.correctNote = ''
    tk.correctOpen = true
  }
}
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
      <TkBtn variant="outline" icon="download">Unduh Template (.xlsx)</TkBtn>
      <TkBtn variant="outline" icon="upload">Impor Excel (.xlsx)</TkBtn>
      <TkBtn icon="file">Ekspor Laporan</TkBtn>
    </div>
  </div>
  <div class="cash-summary four">
    <TkCard
      ><span>Saldo terkini</span>
      <h2>Rp 18.750.000</h2>
      <p>Saldo mutasi akumulatif</p></TkCard
    >
    <TkCard
      ><span>Pemasukan</span>
      <h2 class="positive">Rp 8.350.000</h2>
      <p>Donasi &amp; tromol masjid</p></TkCard
    >
    <TkCard
      ><span>Pengeluaran</span>
      <h2 class="negative">Rp 2.175.000</h2>
      <p>Operasional &amp; kegiatan</p></TkCard
    >
    <TkCard
      ><span>Surplus bersih</span>
      <h2 class="positive">Rp 6.175.000</h2>
      <p>Sesuai format ISAK 35</p></TkCard
    >
  </div>
  <TkCard class="table-card">
    <div class="table-title">
      <div>
        <h2><TkIcon name="wallet" :size="17" /> Buku Mutasi Transaksi (Append-Only)</h2>
        <p>Seluruh transaksi tercatat permanen</p>
      </div>
      <TkBtn variant="outline" icon="plus" :disabled="tk.offline">Tambah mutasi</TkBtn>
    </div>
    <div class="desktop-table">
      <table>
        <thead>
          <tr>
            <th v-for="h in heads" :key="h">{{ h }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(r, i) in rows" :key="`${r[1] ?? ''}-${i}`">
            <td v-for="(v, j) in r" :key="j" :class="j > 3 ? 'money' : ''">
              <TkPill v-if="j === 3" :tone="tone(v)" :icon="ic(v) as any">{{ v }}</TkPill>
              <template v-else>{{ v }}</template>
              <small v-if="j === 1 && i === 0" class="auto-label"
                >Otomatis · tidak dapat diubah</small
              >
            </td>
            <td>
              <button class="text-button" :disabled="i === 0 || tk.offline" @click="correct">
                Koreksi
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div class="mobile-transactions">
      <div v-for="(r, i) in rows" :key="`${r[1] ?? ''}-${i}`" class="transaction">
        <div>
          <b>{{ r[1] }}</b
          ><span>{{ r[0] }} · {{ r[2] }}</span>
        </div>
        <div>
          <strong :class="{ positive: r[3] === 'Masuk' }">{{ r[4] }}</strong
          ><button :disabled="i === 0 || tk.offline" @click="correct">Koreksi</button>
        </div>
      </div>
    </div>
    <div class="pagination">
      <span>1–4 dari 28 transaksi</span>
      <div>
        <TkBtn variant="ghost">Sebelumnya</TkBtn><TkBtn variant="outline">Berikutnya</TkBtn>
      </div>
    </div>
  </TkCard>
</template>