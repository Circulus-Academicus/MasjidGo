<script setup lang="ts">
import { computed, ref } from 'vue'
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
import { lectureRows } from '../data'
import { ui } from '../store'

const tab = ref('Semua')
const tabs = [
  ['Semua', 126],
  ['OK', 112],
  ['Ditandai', 9],
  ['Dihapus', 5],
] as const
const rows = computed(() =>
  lectureRows.filter((r) => tab.value === 'Semua' || r.status === tab.value),
)
const columns = [
  { key: 'title', label: 'Judul Kajian', width: 270 },
  { key: 'mosque', label: 'Masjid', width: 200 },
  { key: 'speaker', label: 'Pemateri', width: 180 },
  { key: 'date', label: 'Tanggal', width: 120 },
  { key: 'reason', label: 'Alasan Laporan', width: 210 },
  { key: 'status', label: 'Status', width: 120 },
  { key: 'action', label: 'Aksi', width: 200 },
]
const tone = (s: string) => (s === 'OK' ? 'green' : s === 'Ditandai' ? 'orange' : 'red')
const act = (action: string, title: string) =>
  (ui.dialog = { type: 'moderation', data: { action, title } })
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
      <SearchBox placeholder="Cari judul, masjid, atau pemateri..." />
      <UiField label="Rentang tanggal"
        ><template #icon><Clock3 :size="13" /></template
        ><UiInput model-value="01 Jun — 30 Jun 2025"
      /></UiField>
    </div>
    <DataTable :columns="columns" :rows="rows" :min-width="1300">
      <template #cell-title="{ row }"
        ><strong :title="row.title">{{ row.title }}</strong></template
      >
      <template #cell-mosque="{ row }"
        ><span :title="row.mosque">{{ row.mosque }}</span></template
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
            @click="act('Tandai', row.title)"
            >Tandai</UiButton
          >
          <UiButton
            v-if="row.status === 'Ditandai' || row.status === 'Dihapus'"
            variant="secondary"
            class="small"
            @click="act('Pulihkan', row.title)"
          >
            <template #icon><RotateCcw :size="13" /></template>Pulihkan
          </UiButton>
          <UiButton
            v-if="row.status !== 'Dihapus'"
            variant="ghost"
            class="small danger-text"
            @click="act('Hapus', row.title)"
          >
            <template #icon><Trash2 :size="13" /></template>Hapus
          </UiButton>
        </div>
      </template>
    </DataTable>
    <TablePagination :count="rows.length" />
  </UiCard>
</template>
