<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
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
import { usePagination } from '../lists'
import { admin, ui } from '../store'

const route = useRoute()
// Pencarian dari kotak cari di topbar dibawa lewat ?q=
const search = ref(String(route.query.q ?? ''))
watch(
  () => route.query.q,
  (q) => (search.value = String(q ?? '')),
)
const status = ref('Semua')
const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()

  return admin.mosques.filter(
    (r) =>
      (r.name + r.admin + r.city).toLowerCase().includes(q) &&
      (status.value === 'Semua' || r.status === status.value),
  )
})
const pager = usePagination(() => filtered.value)
watch([search, status], pager.reset)
const columns = [
  { key: 'name', label: 'Nama' },
  { key: 'city', label: 'Kota' },
  { key: 'admin', label: 'Takmir Utama' },
  { key: 'status', label: 'Status' },
  { key: 'action', label: 'Aksi' },
]
const tone = (s: string) => (s === 'Terverifikasi' ? 'green' : s === 'Dibekukan' ? 'red' : 'orange')
const countOf = (s: string) => admin.mosques.filter((r) => r.status === s).length
const stats = computed(() => [
  ['Total Masjid', String(admin.mosques.length)],
  ['Terverifikasi', String(countOf('Terverifikasi'))],
  ['Menunggu', String(countOf('Menunggu'))],
  ['Dibekukan', String(countOf('Dibekukan'))],
])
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
    <DataTable :columns="columns" :rows="pager.rows.value">
      <template #cell-name="{ row }"
        ><span class="mosque-name"
          ><i><Mosque :size="16" /></i><strong>{{ row.name }}</strong></span
        ></template
      >
      <template #cell-status="{ row }"
        ><UiBadge :tone="tone(row.status)">{{ row.status }}</UiBadge></template
      >
      <template #cell-action="{ row }">
        <UiButton
          v-if="row.status === 'Dibekukan'"
          variant="secondary"
          class="small"
          @click="ui.dialog = { type: 'unfreeze', data: row }"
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
    <TablePagination
      :page="pager.page.value"
      :page-count="pager.pageCount.value"
      :total="pager.total.value"
      :from="pager.from.value"
      :to="pager.to.value"
      @prev="pager.prev"
      @next="pager.next"
    />
  </UiCard>
</template>
