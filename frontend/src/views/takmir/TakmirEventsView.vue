<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import { RouterLink } from 'vue-router'
import {
  CalendarDays,
  Plus,
  Users,
  Clock,
  X,
  QrCode,
  Gift,
} from 'lucide-vue-next'
import TakmirLayout from '@/layouts/TakmirLayout.vue'
import { eventService } from '@/services/eventService'
import { useAuthStore } from '@/stores/auth'
import { formatDateTimeIndo } from '@/utils/format'
import { ApiClientError } from '@/services/api'
import type { EventItem } from '@/types'

const authStore = useAuthStore()

const events = ref<EventItem[]>([])
const isLoading = ref(true)
const activeMosqueId = computed(() => authStore.activeMosqueId)

// Modal: Buat Kajian
const isCreateEventModalOpen = ref(false)
const eventTitle = ref('')
const eventSpeaker = ref('')
const eventStartsAt = ref('')
const eventQuota = ref<number>(100)
const isSubmittingEvent = ref(false)

async function loadEvents() {
  if (!activeMosqueId.value) {
    isLoading.value = false
    return
  }
  try {
    isLoading.value = true
    const list = await eventService.listEvents({
      mosque_id: activeMosqueId.value,
    })
    events.value = Array.isArray(list) ? list : []
  } catch (err) {
    console.warn(err)
  } finally {
    isLoading.value = false
  }
}

async function handleCreateEvent() {
  if (!activeMosqueId.value || !eventTitle.value || !eventSpeaker.value || !eventStartsAt.value) {
    alert('Harap lengkapi semua kolom kajian.')
    return
  }
  try {
    isSubmittingEvent.value = true
    await eventService.createEvent(activeMosqueId.value, {
      title: eventTitle.value.trim(),
      speaker: eventSpeaker.value.trim(),
      starts_at: new Date(eventStartsAt.value).toISOString(),
      quota: eventQuota.value,
      status: 'published',
    })
    isCreateEventModalOpen.value = false
    eventTitle.value = ''
    eventSpeaker.value = ''
    eventStartsAt.value = ''
    await loadEvents()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      alert(err.message)
    } else {
      alert('Gagal membuat kajian.')
    }
  } finally {
    isSubmittingEvent.value = false
  }
}

onMounted(() => {
  loadEvents()
})

watch(
  () => authStore.activeMosqueId,
  () => {
    loadEvents()
  }
)
</script>

<template>
  <TakmirLayout>
    <div class="space-y-6">
      <!-- Header Action Bar -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h2 class="text-lg font-bold text-content-primary">Manajemen Jadwal Kajian</h2>
          <p class="text-xs text-content-secondary mt-0.5">
            Publikasikan sesi kajian majelis taklim dan atur kuota kehadiran jamaah.
          </p>
        </div>

        <button
          type="button"
          @click="isCreateEventModalOpen = true"
          class="px-4 py-2 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl shadow-sm transition flex items-center gap-1.5 self-start sm:self-auto"
        >
          <Plus class="w-4 h-4" />
          <span>Buat Kajian Baru</span>
        </button>
      </div>

      <!-- Events List -->
      <div v-if="isLoading" class="space-y-3">
        <div v-for="i in 3" :key="i" class="h-24 bg-slate-100 rounded-xl animate-pulse"></div>
      </div>

      <div v-else-if="events.length === 0" class="p-12 bg-surface border border-line rounded-2xl text-center shadow-card">
        <CalendarDays class="w-10 h-10 text-content-muted mx-auto mb-2" />
        <h3 class="text-sm font-bold text-content-primary">Belum Ada Kajian Terjadwal</h3>
        <p class="text-xs text-content-secondary mt-1 max-w-sm mx-auto">
          Mulai dengan membuat sesi kajian untuk mengaktifkan pendaftaran jamaah dan sistem presensi QR.
        </p>
        <button
          type="button"
          @click="isCreateEventModalOpen = true"
          class="mt-4 px-4 py-2 bg-primary-700 text-white font-semibold text-xs rounded-xl hover:bg-primary-800 transition"
        >
          + Tambah Kajian Pertama
        </button>
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div
          v-for="ev in events"
          :key="ev.id"
          class="bg-surface border border-line rounded-2xl p-5 shadow-card flex flex-col justify-between space-y-4"
        >
          <div>
            <div class="flex items-center justify-between text-xs mb-1.5">
              <span class="font-bold text-primary-700 uppercase tracking-wider text-[10px] px-2 py-0.5 rounded bg-primary-50 border border-primary-200">
                {{ ev.status }}
              </span>
              <span class="tabular-nums text-content-muted text-[11px]">
                {{ formatDateTimeIndo(ev.starts_at) }}
              </span>
            </div>

            <h3 class="text-base font-bold text-content-primary">{{ ev.title }}</h3>
            <p class="text-xs text-content-secondary mt-0.5">Narasumber: {{ ev.speaker }}</p>

            <div class="mt-3 pt-3 border-t border-line flex flex-col gap-2 text-xs">
              <div class="flex items-center justify-between text-content-secondary">
                <span class="flex items-center gap-1.5 tabular-nums">
                  <Users class="w-3.5 h-3.5 text-primary-700" />
                  Terdaftar: {{ ev.registered_count || 0 }} / {{ ev.quota }} jamaah
                </span>
                <span
                  v-if="ev.voucher_campaign"
                  class="px-2 py-0.5 rounded text-[10px] font-bold bg-emerald-100 text-emerald-800 flex items-center gap-1"
                >
                  <Gift class="w-3 h-3 text-emerald-700" />
                  <span>Kupon: {{ ev.voucher_campaign.quota_total }} Porsi</span>
                </span>
                <span
                  v-else
                  class="px-2 py-0.5 rounded text-[10px] font-medium bg-slate-100 text-slate-600"
                >
                  Hanya Kajian (Tanpa Kupon)
                </span>
              </div>
            </div>
          </div>

          <!-- Bottom Action Buttons -->
          <div class="flex items-center justify-between pt-3 border-t border-line gap-2">
            <RouterLink
              :to="`/takmir/vouchers?event_id=${ev.id}`"
              :class="[
                'px-3 py-1.5 text-xs font-bold rounded-lg transition flex items-center gap-1.5',
                ev.voucher_campaign
                  ? 'bg-emerald-50 hover:bg-emerald-100 text-primary-800 border border-emerald-200'
                  : 'bg-slate-50 hover:bg-slate-100 text-content-primary border border-line',
              ]"
            >
              <Gift class="w-3.5 h-3.5 text-primary-700" />
              <span>{{ ev.voucher_campaign ? 'Kelola Kupon Konsumsi' : '+ Atur Kupon Konsumsi' }}</span>
            </RouterLink>

            <RouterLink
              to="/takmir/scanner"
              class="px-3 py-1.5 bg-slate-50 hover:bg-slate-100 text-content-secondary border border-line text-xs font-semibold rounded-lg transition flex items-center gap-1.5"
            >
              <QrCode class="w-3.5 h-3.5 text-content-secondary" />
              <span>Presensi</span>
            </RouterLink>
          </div>
        </div>
      </div>
    </div>

    <!-- Modal: Buat Kajian Baru -->
    <div
      v-if="isCreateEventModalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60"
      role="dialog"
      aria-modal="true"
    >
      <div class="bg-surface rounded-2xl border border-line max-w-md w-full p-6 shadow-2xl animate-in fade-in zoom-in-95">
        <div class="flex items-center justify-between pb-3 border-b border-line mb-4">
          <h3 class="text-sm font-bold text-content-primary">Buat Kajian Majelis Baru</h3>
          <button
            type="button"
            @click="isCreateEventModalOpen = false"
            class="p-1 rounded text-content-secondary hover:text-content-primary"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <form @submit.prevent="handleCreateEvent" class="space-y-3.5">
          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">Judul Kajian</label>
            <input
              v-model="eventTitle"
              type="text"
              placeholder="Contoh: Kajian Fiqih Muamalah Kontemporer"
              required
              class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">Narasumber / Ustadz</label>
            <input
              v-model="eventSpeaker"
              type="text"
              placeholder="Contoh: Ustadz Dr. Abdullah, M.A."
              required
              class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">Waktu & Tanggal Mulai</label>
            <input
              v-model="eventStartsAt"
              type="datetime-local"
              required
              class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">Target Kuota Jamaah</label>
            <input
              v-model.number="eventQuota"
              type="number"
              min="1"
              required
              class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page tabular-nums"
            />
          </div>

          <div class="p-2.5 rounded-lg bg-slate-50 border border-line text-[11px] text-content-secondary leading-relaxed">
            <span class="font-bold text-content-primary">Catatan:</span> Formulir ini hanya membuat jadwal kajian. Program kupon konsumsi Jumat Berkah dapat dibuat terpisah di formulir kampanye konsumsi setelah kajian diterbitkan.
          </div>

          <div class="pt-3 flex justify-end gap-2 border-t border-line">
            <button
              type="button"
              @click="isCreateEventModalOpen = false"
              class="px-4 py-2 border border-line rounded-xl text-xs font-semibold text-content-secondary hover:bg-slate-50"
            >
              Batal
            </button>
            <button
              type="submit"
              :disabled="isSubmittingEvent"
              class="px-5 py-2 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl shadow transition disabled:opacity-50"
            >
              {{ isSubmittingEvent ? 'Menyimpan...' : 'Terbitkan Kajian' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </TakmirLayout>
</template>
