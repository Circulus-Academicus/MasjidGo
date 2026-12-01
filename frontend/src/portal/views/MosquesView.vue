<script setup lang="ts">
import { computed, ref } from 'vue'
import { LockKeyhole, Mosque, RotateCcw, SlidersHorizontal } from '@lucide/vue'
import PageTitle from '../components/PageTitle.vue'
import UiCard from '../components/UiCard.vue'
import UiBadge from '../components/UiBadge.vue'
import UiField from '../components/UiField.vue'
import UiSelect from '../components/UiSelect.vue'
import UiButton from '../components/UiButton.vue'
import SearchBox from '../components/SearchBox.vue'
import DataTable from '../components/DataTable.vue'
import TablePagination from '../components/TablePagination.vue'
import { mosqueRows } from '../data'
import { ui } from '../store'

const search = ref('')
const status = ref('Semua')
const filtered = computed(() =>
  mosqueRows.filter(
    (r) =>
      r.name.toLowerCase().includes(search.value.toLowerCase()) &&
      (status.value === 'Semua' || r.status === status.value),
  ),
)
const columns = [
  { key: 'name', label: 'Nama' },
  { key: 'city', label: 'Kota' },
  { key: 'admin', label: 'Takmir Utama' },
  { key: 'status', label: 'Status' },
  { key: 'action', label: 'Aksi' },
]
const tone = (s: string) => (s === 'Terverifikasi' ? 'green' : s === 'Dibekukan' ? 'red' : 'orange')
const stats = [
  ['Total Masjid', '1.284'],
  ['Terverifikasi', '1.192'],
  ['Menunggu', '76'],
  ['Dibekukan', '16'],
]
</script>
<template>
  <PageTitle
    title="Masjid"
    description="Lihat dan kelola seluruh masjid yang terdaftar di MasjidGo."
  />
  <div class="mini-stats">
    <UiCard v-for="s in stats" :key="s[0]"
      ><span>{{ s[0] }}</span
      ><strong :class="{ 'red-text': s[0] === 'Dibekukan' }">{{ s[1] }}</strong></UiCard
    >
  </div>
  <UiCard>
    <div class="filter-bar">
      <SearchBox v-model="search" placeholder="Cari nama masjid atau takmir..." />
      <UiField label="Status"
        ><template #icon><SlidersHorizontal :size="13" /></template>
        <UiSelect v-model="status"
          ><option>Semua</option>
          <option>Menunggu</option>
          <option>Terverifikasi</option>
          <option>Dibekukan</option></UiSelect
        >
      </UiField>
    </div>
    <DataTable :columns="columns" :rows="filtered">
      <template #cell-name="{ row }"
        ><span class="mosque-name"
          ><i><Mosque :size="16" /></i><strong>{{ row.name }}</strong></span
        ></template
      >
      <template #cell-status="{ row }"
        ><UiBadge :tone="tone(row.status)">{{ row.status }}</UiBadge></template
      >
      <template #cell-action="{ row }">
        <UiButton v-if="row.status === 'Dibekukan'" variant="secondary" class="small"
          ><template #icon><RotateCcw :size="13" /></template>Pulihkan</UiButton
        >
        <UiButton
          v-else
          variant="ghost"
          class="small danger-text"
          @click="ui.dialog = { type: 'freeze', data: row }"
          ><template #icon><LockKeyhole :size="13" /></template>Bekukan</UiButton
        >
      </template>
    </DataTable>
    <TablePagination :count="filtered.length" />
  </UiCard>
</template>
