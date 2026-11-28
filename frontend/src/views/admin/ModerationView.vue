<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import {
  ShieldAlert,
  Flag,
  Trash2,
  RotateCcw,
  CheckCircle2,
  AlertTriangle,
  Building2,
} from 'lucide-vue-next'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { adminService } from '@/services/adminService'
import { formatDateTimeIndo } from '@/utils/format'
import { ApiClientError } from '@/services/api'
import type { EventItem, ModerationStatus } from '@/types'

const events = ref<EventItem[]>([])
const isLoading = ref(true)
const selectedFilter = ref<'all' | 'ok' | 'flagged' | 'removed'>('all')

async function loadModerationList() {
  try {
    isLoading.value = true
    const list = await adminService.listEventsForModeration()
    events.value = Array.isArray(list) ? list : []
  } catch (err) {
    console.warn(err)
  } finally {
    isLoading.value = false
  }
}

const filteredEvents = computed(() => {
  if (selectedFilter.value === 'all') return events.value
  return events.value.filter((e) => e.moderation_status === selectedFilter.value)
})

async function handleFlag(eventId: string) {
  try {
    await adminService.flagEvent(eventId)
    alert('Kajian telah ditandai (flagged) untuk pemeriksaan lanjutan.')
    await loadModerationList()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) alert(err.message)
  }
}

async function handleRemove(eventId: string) {
  if (!confirm('Hapus kajian ini dari tampilan publik jamaah?')) return
  try {
    await adminService.removeEvent(eventId)
    alert('Kajian telah dihapus dari publik.')
    await loadModerationList()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) alert(err.message)
  }
}

async function handleRestore(eventId: string) {
  try {
    await adminService.restoreEvent(eventId)
    alert('Status kajian dipulihkan (OK).')
    await loadModerationList()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) alert(err.message)
  }
}

onMounted(() => {
  loadModerationList()
})
</script>

<template>
  <AdminLayout>
    <div class="space-y-6">
      <div class="flex flex-col md:flex-row md:items-center justify-between gap-4 pb-4 border-b border-line">
        <div>
          <h2 class="text-xl font-black text-content-primary">Moderasi Kajian & Majelis Ilmu</h2>
          <p class="text-xs text-content-secondary mt-0.5">
            Pengawasan konten dakwah publik untuk mencegah ujaran kebencian, radikalisme, atau materi yang tidak pantas.
          </p>
        </div>

        <!-- Filter Segmented Tabs -->
        <div class="flex p-1 bg-slate-200/80 rounded-xl border border-line text-xs font-bold self-start md:self-auto">
          <button
            type="button"
            @click="selectedFilter = 'all'"
            :class="[
              'px-3 py-1.5 rounded-lg transition',
              selectedFilter === 'all' ? 'bg-white text-content-primary shadow-sm' : 'text-content-secondary hover:text-content-primary',
            ]"
          >
            Semua
          </button>
          <button
            type="button"
            @click="selectedFilter = 'ok'"
            :class="[
              'px-3 py-1.5 rounded-lg transition',
              selectedFilter === 'ok' ? 'bg-white text-semantic-success shadow-sm' : 'text-content-secondary hover:text-content-primary',
            ]"
          >
            OK
          </button>
          <button
            type="button"
            @click="selectedFilter = 'flagged'"
            :class="[
              'px-3 py-1.5 rounded-lg transition',
              selectedFilter === 'flagged' ? 'bg-white text-amber-700 shadow-sm' : 'text-content-secondary hover:text-content-primary',
            ]"
          >
            Ditandai
          </button>
          <button
            type="button"
            @click="selectedFilter = 'removed'"
            :class="[
              'px-3 py-1.5 rounded-lg transition',
              selectedFilter === 'removed' ? 'bg-white text-semantic-danger shadow-sm' : 'text-content-secondary hover:text-content-primary',
            ]"
          >
            Dihapus
          </button>
        </div>
      </div>

      <!-- Moderation Table -->
      <div class="bg-surface border border-line rounded-2xl overflow-hidden shadow-card">
        <div class="overflow-x-auto">
          <table class="w-full text-left text-xs border-collapse">
            <thead class="bg-slate-50 border-b border-line text-content-secondary">
              <tr>
                <th class="py-3 px-4 font-semibold">Judul Kajian & Pemateri</th>
                <th class="py-3 px-4 font-semibold">Masjid Penyelenggara</th>
                <th class="py-3 px-4 font-semibold">Waktu Pelaksanaan</th>
                <th class="py-3 px-4 font-semibold">Status Moderasi</th>
                <th class="py-3 px-4 font-semibold">Alasan Laporan</th>
                <th class="py-3 px-4 font-semibold text-right">Tindakan Moderasi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-line text-content-primary">
              <tr v-if="isLoading">
                <td colspan="6" class="py-8 text-center text-content-muted">Memuat data moderasi...</td>
              </tr>
              <tr v-else-if="filteredEvents.length === 0">
                <td colspan="6" class="py-10 text-center text-content-secondary">
                  Tidak ada kajian pada filter ini.
                </td>
              </tr>
              <tr
                v-for="ev in filteredEvents"
                :key="ev.id"
                class="hover:bg-slate-50 transition"
              >
                <!-- Title & Speaker -->
                <td class="py-3 px-4">
                  <p class="font-bold text-content-primary">{{ ev.title }}</p>
                  <p class="text-[11px] text-content-secondary">Ustadz: {{ ev.speaker }}</p>
                </td>

                <!-- Mosque -->
                <td class="py-3 px-4 font-medium text-slate-700">
                  {{ ev.mosque?.name || 'Masjid Terdaftar' }}
                </td>

                <!-- Time -->
                <td class="py-3 px-4 tabular-nums text-content-secondary whitespace-nowrap">
                  {{ formatDateTimeIndo(ev.starts_at) }}
                </td>

                <!-- Status Badge -->
                <td class="py-3 px-4">
                  <span
                    :class="[
                      'px-2 py-0.5 rounded text-[10px] font-bold uppercase',
                      ev.moderation_status === 'ok'
                        ? 'bg-emerald-100 text-emerald-800'
                        : ev.moderation_status === 'flagged'
                        ? 'bg-amber-100 text-amber-900'
                        : 'bg-red-100 text-red-800',
                    ]"
                  >
                    {{ ev.moderation_status }}
                  </span>
                </td>

                <!-- Report Reason -->
                <td class="py-3 px-4 text-content-secondary max-w-xs truncate">
                  {{ ev.moderation_status === 'flagged' ? 'Laporan konten dari jamaah sekitar' : '-' }}
                </td>

                <!-- Actions -->
                <td class="py-3 px-4 text-right whitespace-nowrap">
                  <div class="inline-flex items-center gap-1.5">
                    <button
                      v-if="ev.moderation_status !== 'flagged'"
                      type="button"
                      @click="handleFlag(ev.id)"
                      class="px-2.5 py-1 rounded bg-amber-50 hover:bg-amber-100 text-amber-800 border border-amber-200 text-[11px] font-bold transition flex items-center gap-1"
                    >
                      <Flag class="w-3 h-3" />
                      <span>Tandai</span>
                    </button>

                    <button
                      v-if="ev.moderation_status !== 'removed'"
                      type="button"
                      @click="handleRemove(ev.id)"
                      class="px-2.5 py-1 rounded bg-red-50 hover:bg-red-100 text-semantic-danger border border-red-200 text-[11px] font-bold transition flex items-center gap-1"
                    >
                      <Trash2 class="w-3 h-3" />
                      <span>Hapus</span>
                    </button>

                    <button
                      v-if="ev.moderation_status !== 'ok'"
                      type="button"
                      @click="handleRestore(ev.id)"
                      class="px-2.5 py-1 rounded bg-emerald-50 hover:bg-emerald-100 text-primary-800 border border-emerald-200 text-[11px] font-bold transition flex items-center gap-1"
                    >
                      <RotateCcw class="w-3 h-3" />
                      <span>Pulihkan</span>
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </AdminLayout>
</template>
