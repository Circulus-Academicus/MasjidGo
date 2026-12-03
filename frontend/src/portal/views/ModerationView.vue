<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Clock3, RotateCcw, Trash2 } from '@lucide/vue'
import PageTitle from '../components/PageTitle.vue'
import UiCard from '../components/UiCard.vue'
import UiBadge from '../components/UiBadge.vue'
import UiField from '../components/UiField.vue'
import UiInput from '../components/UiInput.vue'
import UiButton from '../components/UiButton.vue'
import SearchBox from '../components/SearchBox.vue'
import DataTable from '../components/DataTable.vue'
import TablePagination from '../components/TablePagination.vue'
import { inDateRange, usePagination } from '../lists'
import type { LectureRow } from '../data'
import { admin, ui } from '../store'

const tab = ref('Semua')
const search = ref('')
const dateFrom = ref('')
const dateTo = ref('')
const count = (s: string) => admin.lectures.filter((r) => s === 'Semua' || r.status === s).length
const tabs = computed(() =>
  (['Semua', 'OK', 'Ditandai', 'Dihapus'] as const).map((t) => [t, count(t)] as const),
)
const rows = computed(() =>
  admin.lectures.filter(
    (r) =>
      (tab.value === 'Semua' || r.status === tab.value) &&
      (r.title + r.mosque + r.speaker).toLowerCase().includes(search.value.trim().toLowerCase()) &&
      inDateRange(r.date, dateFrom.value, dateTo.value),
  ),
)
const pager = usePagination(() => rows.value)
watch([tab, search, dateFrom, dateTo], pager.reset)
const columns = [
  { key: 'title', label: 'Judul Kajian', width: 190 },
  { key: 'mosque', label: 'Masjid', width: 140 },
  { key: 'speaker', label: 'Pemateri', width: 110 },
  { key: 'date', label: 'Tanggal', width: 92 },
  { key: 'reason', label: 'Alasan Laporan', width: 120 },
  { key: 'status', label: 'Status', width: 92 },
  { key: 'action', label: 'Aksi', width: 190 },
]
const tone = (s: string) => (s === 'OK' ? 'green' : s === 'Ditandai' ? 'orange' : 'red')
const act = (action: string, row: LectureRow) =>
  (ui.dialog = { type: 'moderation', data: { action, id: row.id, title: row.title } })
</script>
<template>
  <PageTitle
    title="Moderasi Kajian"
    description="Jaga kualitas dan keamanan konten kajian di MasjidGo."
  />
  <UiCard>
    <div class="tabs spacious">
      <button v-for="t in tabs" :key="t[0]" :class="{ active: tab === t[0] }" @click="tab = t[0]">
        {{ t[0] }}<span>{{ t[1] }}</span>
      </button>
    </div>
    <div class="filter-bar">
      <SearchBox v-model="search" placeholder="Cari judul, masjid, atau pemateri..." />
      <UiField label="Dari tanggal"
        ><template #icon><Clock3 :size="13" /></template><UiInput v-model="dateFrom" type="date"
      /></UiField>
      <UiField label="Sampai tanggal"
        ><template #icon><Clock3 :size="13" /></template><UiInput v-model="dateTo" type="date"
      /></UiField>
    </div>
    <DataTable :columns="columns" :rows="pager.rows.value">
      <template #cell-title="{ row }"
        ><strong :title="row.title">{{ row.title }}</strong></template
      >
      <template #cell-mosque="{ row }"
        ><span :title="row.mosque">{{ row.mosque }}</span></template
      >
      <template #cell-speaker="{ row }"
        ><span :title="row.speaker">{{ row.speaker }}</span></template
      >
      <template #cell-reason="{ row }"
        ><span :title="row.reason">{{ row.reason }}</span></template
      >
      <template #cell-status="{ row }"
        ><UiBadge :tone="tone(row.status)">{{ row.status }}</UiBadge></template
      >
      <template #cell-action="{ row }">
        <div class="inline-actions">
          <UiButton
            v-if="row.status === 'OK'"
            variant="soft"
            class="small"
            @click="act('Tandai', row)"
            >Tandai</UiButton
          >
          <UiButton
            v-if="row.status === 'Ditandai' || row.status === 'Dihapus'"
            variant="secondary"
            class="small"
            @click="act('Pulihkan', row)"
          >
            <template #icon><RotateCcw :size="13" /></template>Pulihkan
          </UiButton>
          <UiButton
            v-if="row.status !== 'Dihapus'"
            variant="ghost"
            class="small danger-text"
            @click="act('Hapus', row)"
          >
            <template #icon><Trash2 :size="13" /></template>Hapus
          </UiButton>
        </div>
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
