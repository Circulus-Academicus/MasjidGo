<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowRight, Clock3, RefreshCw, SlidersHorizontal } from '@lucide/vue'
import PageTitle from '../components/PageTitle.vue'
import UiCard from '../components/UiCard.vue'
import UiBadge from '../components/UiBadge.vue'
import UiField from '../components/UiField.vue'
import UiInput from '../components/UiInput.vue'
import UiSelect from '../components/UiSelect.vue'
import UiButton from '../components/UiButton.vue'
import SearchBox from '../components/SearchBox.vue'
import DataTable from '../components/DataTable.vue'
import TablePagination from '../components/TablePagination.vue'
import { inDateRange, usePagination } from '../lists'
import { admin } from '../store'

const router = useRouter()
const status = ref('Semua')
const search = ref('')
const dateFrom = ref('')
const dateTo = ref('')
const count = (s: string) => admin.kyc.filter((r) => s === 'Semua' || r.status === s).length
const tabs = computed(() =>
  (['Semua', 'Menunggu', 'Disetujui', 'Ditolak'] as const).map((t) => [t, count(t)] as const),
)
const filtered = computed(() =>
  admin.kyc.filter(
    (r) =>
      (status.value === 'Semua' || r.status === status.value) &&
      (r.name + r.dmi + r.city).toLowerCase().includes(search.value.trim().toLowerCase()) &&
      inDateRange(r.date, dateFrom.value, dateTo.value),
  ),
)
const pager = usePagination(() => filtered.value)
watch([status, search, dateFrom, dateTo], pager.reset)
const columns = [
  { key: 'name', label: 'Nama Masjid' },
  { key: 'city', label: 'Kota' },
  { key: 'dmi', label: 'Nomor DMI' },
  { key: 'date', label: 'Tanggal Ajuan' },
  { key: 'status', label: 'Status' },
  { key: 'action', label: 'Aksi' },
]
const tone = (s: string) => (s === 'Disetujui' ? 'green' : s === 'Ditolak' ? 'red' : 'orange')
const reset = () => {
  status.value = 'Semua'
  search.value = ''
  dateFrom.value = ''
  dateTo.value = ''
}
const review = (id: string) => router.push('/admin/kyc/' + id)
</script>
<template>
  <PageTitle
    title="Verifikasi KYC"
    description="Periksa identitas dan legalitas masjid sebelum diverifikasi."
  />
  <UiCard>
    <div class="filter-bar">
      <SearchBox v-model="search" placeholder="Cari nama masjid atau nomor DMI..." />
      <UiField label="Status"
        ><template #icon><SlidersHorizontal :size="13" /></template>
        <UiSelect v-model="status"
          ><option v-for="t in tabs" :key="t[0]">{{ t[0] }}</option></UiSelect
        >
      </UiField>
      <UiField label="Dari tanggal"
        ><template #icon><Clock3 :size="13" /></template><UiInput v-model="dateFrom" type="date"
      /></UiField>
      <UiField label="Sampai tanggal"
        ><template #icon><Clock3 :size="13" /></template><UiInput v-model="dateTo" type="date"
      /></UiField>
      <UiButton variant="secondary" @click="reset"
        ><template #icon><RefreshCw :size="15" /></template>Atur ulang</UiButton
      >
    </div>
    <div class="tabs">
      <button
        v-for="t in tabs"
        :key="t[0]"
        :class="{ active: status === t[0] }"
        @click="status = t[0]"
      >
        {{ t[0] }}<span>{{ t[1] }}</span>
      </button>
    </div>
    <DataTable :columns="columns" :rows="pager.rows.value">
      <template #cell-name="{ row }"
        ><strong>{{ row.name }}</strong></template
      >
      <template #cell-dmi="{ row }"
        ><span class="mono">{{ row.dmi }}</span></template
      >
      <template #cell-status="{ row }"
        ><UiBadge :tone="tone(row.status)">{{ row.status }}</UiBadge></template
      >
      <template #cell-action="{ row }">
        <button class="row-action" @click="review(row.id)">
          {{ row.status === 'Menunggu' ? 'Tinjau' : 'Lihat' }} <ArrowRight :size="13" />
        </button>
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
