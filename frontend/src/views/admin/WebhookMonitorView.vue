<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import {
  Webhook,
  RefreshCw,
  Code2,
  X,
  Play,
  CheckCircle2,
  AlertTriangle,
} from 'lucide-vue-next'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { adminService } from '@/services/adminService'
import { formatDateTimeIndo } from '@/utils/format'
import { ApiClientError } from '@/services/api'
import type { WebhookEvent } from '@/types'

const webhooks = ref<WebhookEvent[]>([])
const isLoading = ref(true)

const selectedProvider = ref<string>('')
const selectedStatus = ref<string>('')

// Raw JSON Drawer / Modal
const isJsonModalOpen = ref(false)
const selectedWebhookJson = ref<Record<string, unknown> | null>(null)
const selectedWebhookId = ref<string>('')

// Replay action status
const isReplayingId = ref<string | null>(null)

async function loadWebhooks() {
  try {
    isLoading.value = true
    const list = await adminService.listWebhooks({
      provider: selectedProvider.value || undefined,
      status: selectedStatus.value || undefined,
    })
    webhooks.value = Array.isArray(list) ? list : []
  } catch (err) {
    console.warn(err)
  } finally {
    isLoading.value = false
  }
}

function openJsonViewer(webhook: WebhookEvent) {
  selectedWebhookJson.value = webhook.payload
  selectedWebhookId.value = webhook.id
  isJsonModalOpen.value = true
}

async function handleReplay(id: string) {
  try {
    isReplayingId.value = id
    await adminService.replayWebhook(id)
    alert('Webhook berhasil diproses ulang (replayed). Status diperbarui!')
    await loadWebhooks()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      alert(err.message)
    } else {
      alert('Gagal memproses ulang webhook.')
    }
  } finally {
    isReplayingId.value = null
  }
}

onMounted(() => {
  loadWebhooks()
})

watch(
  () => [selectedProvider.value, selectedStatus.value],
  () => {
    loadWebhooks()
  }
)
</script>

<template>
  <AdminLayout>
    <div class="space-y-6">
      <div class="flex flex-col md:flex-row md:items-center justify-between gap-4 pb-4 border-b border-line">
        <div>
          <h2 class="text-xl font-black text-content-primary">Monitoring & Replay Webhook Gateway</h2>
          <p class="text-xs text-content-secondary mt-0.5">
            Log teknis penerimaan notifikasi callback pembayaran dari payment gateway nasional.
          </p>
        </div>

        <!-- Filters -->
        <div class="flex flex-wrap items-center gap-2">
          <!-- Provider Filter -->
          <select
            v-model="selectedProvider"
            class="px-3 py-1.5 text-xs font-semibold rounded-xl border border-line bg-surface focus:border-primary-600 focus:outline-none"
          >
            <option value="">Semua Penyedia</option>
            <option value="xendit">Xendit</option>
            <option value="midtrans">Midtrans</option>
          </select>

          <!-- Status Filter -->
          <select
            v-model="selectedStatus"
            class="px-3 py-1.5 text-xs font-semibold rounded-xl border border-line bg-surface focus:border-primary-600 focus:outline-none"
          >
            <option value="">Semua Status</option>
            <option value="failed">Gagal (Failed)</option>
            <option value="processed">Diproses / Sukses (Processed)</option>
            <option value="received">Diterima (Received)</option>
          </select>

          <button
            type="button"
            @click="loadWebhooks"
            class="p-2 rounded-xl border border-line bg-surface hover:bg-slate-50 transition"
            title="Segarkan Log"
          >
            <RefreshCw class="w-4 h-4 text-content-secondary" :class="{ 'animate-spin': isLoading }" />
          </button>
        </div>
      </div>

      <!-- Technical Log Table -->
      <div class="bg-surface border border-line rounded-2xl overflow-hidden shadow-card">
        <div class="overflow-x-auto">
          <table class="w-full text-left text-xs border-collapse">
            <thead class="bg-slate-50 border-b border-line text-content-secondary">
              <tr>
                <th class="py-3 px-4 font-semibold">Event ID & Provider</th>
                <th class="py-3 px-4 font-semibold">Payload Hash</th>
                <th class="py-3 px-4 font-semibold">Waktu Diterima</th>
                <th class="py-3 px-4 font-semibold">Status Pemrosesan</th>
                <th class="py-3 px-4 font-semibold text-right">Inspeksi & Replay</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-line text-content-primary">
              <tr v-if="isLoading">
                <td colspan="5" class="py-8 text-center text-content-muted">Memuat log webhook...</td>
              </tr>
              <tr v-else-if="webhooks.length === 0">
                <td colspan="5" class="py-10 text-center text-content-secondary">
                  Belum ada log webhook pada filter ini.
                </td>
              </tr>
              <tr
                v-for="wh in webhooks"
                :key="wh.id"
                class="hover:bg-slate-50 transition font-mono"
              >
                <!-- Event ID & Provider -->
                <td class="py-3 px-4">
                  <span class="font-bold uppercase text-[10px] px-2 py-0.5 rounded bg-slate-200 text-slate-800 mr-2">
                    {{ wh.provider }}
                  </span>
                  <span class="text-content-primary">{{ wh.event_id }}</span>
                </td>

                <!-- Payload Hash -->
                <td class="py-3 px-4 text-content-muted text-[11px] truncate max-w-xs">
                  {{ wh.payload_hash }}
                </td>

                <!-- Time -->
                <td class="py-3 px-4 text-content-secondary tabular-nums whitespace-nowrap">
                  {{ formatDateTimeIndo(wh.received_at) }}
                </td>

                <!-- Status -->
                <td class="py-3 px-4">
                  <span
                    :class="[
                      'px-2 py-0.5 rounded text-[10px] font-bold uppercase',
                      wh.process_status === 'processed' || wh.process_status === 'success'
                        ? 'bg-emerald-100 text-emerald-800'
                        : wh.process_status === 'received'
                        ? 'bg-blue-100 text-blue-800'
                        : 'bg-red-100 text-red-800',
                    ]"
                  >
                    {{ wh.process_status }}
                  </span>
                </td>

                <!-- Actions: Lihat JSON & Replay -->
                <td class="py-3 px-4 text-right whitespace-nowrap font-sans">
                  <div class="inline-flex items-center gap-1.5">
                    <button
                      type="button"
                      @click="openJsonViewer(wh)"
                      class="px-2.5 py-1 rounded bg-slate-100 hover:bg-slate-200 text-content-secondary border border-line text-[11px] font-bold transition flex items-center gap-1"
                    >
                      <Code2 class="w-3 h-3" />
                      <span>Lihat JSON</span>
                    </button>

                    <button
                      type="button"
                      @click="handleReplay(wh.id)"
                      :disabled="isReplayingId === wh.id"
                      class="px-2.5 py-1 rounded bg-primary-50 hover:bg-primary-100 text-primary-800 border border-primary-200 text-[11px] font-bold transition flex items-center gap-1 disabled:opacity-50"
                    >
                      <Play class="w-3 h-3" :class="{ 'animate-spin': isReplayingId === wh.id }" />
                      <span>Replay Webhook</span>
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- JSON Inspector Drawer / Modal -->
    <div
      v-if="isJsonModalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60"
      role="dialog"
      aria-modal="true"
    >
      <div class="bg-surface rounded-2xl border border-line max-w-2xl w-full max-h-[85vh] flex flex-col shadow-2xl overflow-hidden">
        <div class="p-4 border-b border-line flex items-center justify-between bg-slate-900 text-white">
          <div class="flex items-center gap-2">
            <Code2 class="w-4 h-4 text-emerald-400" />
            <h3 class="text-xs font-mono font-bold">Payload Mentah (ID: {{ selectedWebhookId }})</h3>
          </div>
          <button
            type="button"
            @click="isJsonModalOpen = false"
            class="p-1 rounded text-slate-400 hover:text-white"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <div class="p-4 overflow-y-auto flex-1 bg-slate-950 font-mono text-xs text-emerald-300">
          <pre class="whitespace-pre-wrap break-all">{{ JSON.stringify(selectedWebhookJson, null, 2) }}</pre>
        </div>

        <div class="p-3 border-t border-line bg-slate-900 text-right">
          <button
            type="button"
            @click="isJsonModalOpen = false"
            class="px-4 py-1.5 bg-slate-800 hover:bg-slate-700 text-white rounded-lg text-xs font-semibold"
          >
            Tutup
          </button>
        </div>
      </div>
    </div>
  </AdminLayout>
</template>
