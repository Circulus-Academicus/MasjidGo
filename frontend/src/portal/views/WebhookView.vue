<script setup lang="ts">
import { RotateCcw, Settings2, SlidersHorizontal } from '@lucide/vue'
import PageTitle from '../components/PageTitle.vue'
import UiCard from '../components/UiCard.vue'
import UiBadge from '../components/UiBadge.vue'
import UiField from '../components/UiField.vue'
import UiSelect from '../components/UiSelect.vue'
import UiButton from '../components/UiButton.vue'
import SearchBox from '../components/SearchBox.vue'
import DataTable from '../components/DataTable.vue'
import TablePagination from '../components/TablePagination.vue'
import { webhookRows, type WebhookRow } from '../data'
import { ui } from '../store'

const columns = [
  { key: 'time', label: 'Waktu' },
  { key: 'provider', label: 'Penyedia' },
  { key: 'event', label: 'Event' },
  { key: 'status', label: 'Status' },
  { key: 'id', label: 'ID Webhook' },
  { key: 'action', label: 'Aksi', width: 250 },
]
const tone = (s: string) => (s === 'Gagal' ? 'red' : 'green')
const open = (row: WebhookRow) => (ui.drawer = { type: 'webhook', data: row })
</script>
<template>
  <PageTitle
    title="Webhook Pembayaran"
    description="Periksa penerimaan event dan kirim ulang jika diperlukan."
  />
  <UiCard>
    <div class="filter-bar">
      <SearchBox placeholder="Cari ID atau event..." />
      <UiField label="Penyedia"
        ><template #icon><Settings2 :size="13" /></template
        ><UiSelect
          ><option>Semua penyedia</option>
          <option>Midtrans</option>
          <option>Xendit</option></UiSelect
        ></UiField
      >
      <UiField label="Status"
        ><template #icon><SlidersHorizontal :size="13" /></template
        ><UiSelect
          ><option>Semua status</option>
          <option>Gagal</option>
          <option>Diterima</option></UiSelect
        ></UiField
      >
    </div>
    <DataTable :columns="columns" :rows="webhookRows">
      <template #cell-provider="{ row }"
        ><span class="provider"
          ><i>{{ row.provider[0] }}</i
          ><strong>{{ row.provider }}</strong></span
        ></template
      >
      <template #cell-event="{ row }"
        ><code>{{ row.event }}</code></template
      >
      <template #cell-status="{ row }"
        ><UiBadge :tone="tone(row.status)">{{ row.status }}</UiBadge></template
      >
      <template #cell-id="{ row }"
        ><span class="mono">{{ row.id }}</span></template
      >
      <template #cell-action="{ row }">
        <div class="inline-actions webhook-actions">
          <UiButton variant="secondary" class="small" @click="open(row)">Lihat JSON</UiButton>
          <UiButton
            variant="soft"
            class="small"
            :disabled="row.status !== 'Gagal'"
            @click="ui.dialog = { type: 'replay', data: row }"
          >
            <template #icon><RotateCcw :size="13" /></template>Replay Webhook
          </UiButton>
        </div>
      </template>
    </DataTable>
    <TablePagination />
  </UiCard>
</template>
