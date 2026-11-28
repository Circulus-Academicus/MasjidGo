<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import { RouterLink } from 'vue-router'
import {
  Eye,
  EyeOff,
  BookOpen,
  QrCode,
  CalendarPlus,
  Users2,
  Clock,
  ArrowRight,
  ShieldCheck,
  TrendingUp,
  TrendingDown,
  Building,
  Gift,
  HeartHandshake,
} from 'lucide-vue-next'
import TakmirLayout from '@/layouts/TakmirLayout.vue'
import { useAuthStore } from '@/stores/auth'
import { ledgerService } from '@/services/ledgerService'
import { dutyService } from '@/services/dutyService'
import { eventService } from '@/services/eventService'
import { formatRupiah } from '@/utils/format'
import type { LedgerSummary, DutyRoster, EventItem } from '@/types'

const authStore = useAuthStore()

const isBalanceVisible = ref(false)
const summary = ref<LedgerSummary>({ total_in: 0, total_out: 0, balance: 0 })
const todayDuties = ref<DutyRoster[]>([])
const upcomingEvents = ref<EventItem[]>([])
const isLoading = ref(true)

const currentMosqueId = computed(() => authStore.activeMosqueId)

async function loadDashboard() {
  if (!currentMosqueId.value) {
    isLoading.value = false
    return
  }

  try {
    isLoading.value = true
    const todayStr = new Date().toISOString().split('T')[0]

    const [ledgerRes, duties, events] = await Promise.all([
      ledgerService.listEntries(currentMosqueId.value, { limit: 1 }).catch(() => ({
        entries: [],
        summary: { total_in: 0, total_out: 0, balance: 0 },
      })),
      dutyService.listDutyRosters(currentMosqueId.value, {
        start_date: todayStr,
        end_date: todayStr,
      }).catch(() => []),
      eventService.listEvents({
        mosque_id: currentMosqueId.value,
        limit: 3,
      }).catch(() => []),
    ])

    summary.value = ledgerRes?.summary || { total_in: 0, total_out: 0, balance: 0 }
    todayDuties.value = Array.isArray(duties) ? duties : []
    upcomingEvents.value = Array.isArray(events) ? events : []
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  loadDashboard()
})

watch(
  () => authStore.activeMosqueId,
  () => {
    loadDashboard()
  }
)
</script>

<template>
  <TakmirLayout>
    <!-- State: Not registered to any mosque -->
    <div v-if="!currentMosqueId" class="p-8 sm:p-12 bg-surface border border-line rounded-2xl text-center space-y-4 shadow-card max-w-xl mx-auto my-8">
      <div class="w-14 h-14 rounded-2xl bg-primary-50 text-primary-700 flex items-center justify-center mx-auto border border-primary-200">
        <Building class="w-7 h-7" />
      </div>
      <div>
        <h3 class="text-base font-bold text-content-primary">Anda Belum Terdaftar di Masjid Manapun</h3>
        <p class="text-xs text-content-secondary mt-1 max-w-sm mx-auto">
          Daftarkan masjid Anda untuk mulai menggunakan Buku Kas ISAK 35, Scanner Presensi, dan Pengelolaan Kegiatan.
        </p>
      </div>
      <RouterLink
        to="/takmir/onboarding"
        class="inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-primary-700 text-white font-bold text-xs hover:bg-primary-800 transition shadow-sm"
      >
        <span>Daftarkan Masjid Sekarang</span>
        <ArrowRight class="w-4 h-4" />
      </RouterLink>
    </div>

    <!-- State: Active Mosque Dashboard -->
    <div v-else class="space-y-6">
      <!-- Top Overview Grid -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <!-- Card 1: Internal Cash Balance with Eye Sensor Toggle -->
        <div class="bg-surface border border-line rounded-2xl p-5 shadow-card md:col-span-2 flex flex-col justify-between">
          <div>
            <div class="flex items-center justify-between text-xs text-content-secondary mb-1">
              <span class="font-semibold uppercase tracking-wider flex items-center gap-1.5">
                <BookOpen class="w-4 h-4 text-primary-700" />
                Saldo Kas Internal Masjid (Append-Only)
              </span>
              <button
                type="button"
                @click="isBalanceVisible = !isBalanceVisible"
                class="flex items-center gap-1 text-content-secondary hover:text-content-primary px-2 py-0.5 rounded bg-slate-50 border border-line text-[11px]"
                :aria-label="isBalanceVisible ? 'Sembunyikan Saldo' : 'Tampilkan Saldo'"
              >
                <EyeOff v-if="isBalanceVisible" class="w-3.5 h-3.5" />
                <Eye v-else class="w-3.5 h-3.5" />
                <span>{{ isBalanceVisible ? 'Sensor Aktif' : 'Lihat Saldo' }}</span>
              </button>
            </div>

            <div class="my-3">
              <span v-if="isBalanceVisible" class="text-3xl font-black text-content-primary tabular-nums">
                {{ formatRupiah(summary.balance) }}
              </span>
              <span v-else class="text-3xl font-mono font-black text-content-muted tracking-widest">
                Rp &bull;&bull;&bull;&bull;&bull;&bull;&bull;&bull;
              </span>
            </div>
          </div>

          <div class="grid grid-cols-2 gap-3 pt-3 border-t border-line text-xs">
            <div class="flex items-center gap-2">
              <div class="w-7 h-7 rounded-lg bg-emerald-50 text-semantic-success flex items-center justify-center border border-emerald-100">
                <TrendingUp class="w-4 h-4" />
              </div>
              <div>
                <p class="text-[10px] text-content-secondary">Pemasukan Akumulatif</p>
                <p class="font-bold text-content-primary tabular-nums">
                  {{ isBalanceVisible ? formatRupiah(summary.total_in) : 'Rp ••••••' }}
                </p>
              </div>
            </div>

            <div class="flex items-center gap-2">
              <div class="w-7 h-7 rounded-lg bg-red-50 text-semantic-danger flex items-center justify-center border border-red-100">
                <TrendingDown class="w-4 h-4" />
              </div>
              <div>
                <p class="text-[10px] text-content-secondary">Pengeluaran Akumulatif</p>
                <p class="font-bold text-content-primary tabular-nums">
                  {{ isBalanceVisible ? formatRupiah(summary.total_out) : 'Rp ••••••' }}
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Card 2: Mosque KYC Status -->
        <div class="bg-surface border border-line rounded-2xl p-5 shadow-card flex flex-col justify-between">
          <div>
            <span class="text-xs font-semibold text-content-secondary uppercase tracking-wider block mb-1">
              Status Legalitas KYC
            </span>
            <div class="flex items-center gap-2 mt-2">
              <ShieldCheck class="w-6 h-6 text-primary-700" />
              <div>
                <h3 class="text-sm font-bold text-content-primary">Masjid Terverifikasi</h3>
                <p class="text-[11px] text-content-secondary">SK Takmir Sah & Terdata DMI</p>
              </div>
            </div>
          </div>

          <div class="mt-4 pt-3 border-t border-line text-xs text-content-secondary">
            <span>Hak Akses: </span>
            <span class="font-bold uppercase text-primary-800">{{ authStore.currentMosqueRole }}</span>
            <p class="text-[10px] text-content-muted mt-0.5">Semua fitur takmir aktif gratis tanpa batasan kuota.</p>
          </div>
        </div>
      </div>

      <!-- Quick Action Menu Grid -->
      <div>
        <h3 class="text-xs font-bold uppercase tracking-wider text-content-secondary mb-3">
          Menu Operasional Cepat
        </h3>
        <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3">
          <RouterLink
            to="/takmir/events"
            class="p-4 bg-surface border border-line rounded-xl hover:border-primary-600 transition shadow-card flex flex-col items-center text-center group"
          >
            <div class="w-10 h-10 rounded-xl bg-primary-50 text-primary-700 flex items-center justify-center mb-2 group-hover:scale-105 transition">
              <CalendarPlus class="w-5 h-5" />
            </div>
            <span class="text-xs font-bold text-content-primary">Buat Kajian</span>
            <span class="text-[10px] text-content-muted">Jadwal & Kuota</span>
          </RouterLink>

          <RouterLink
            to="/takmir/vouchers"
            class="p-4 bg-surface border border-line rounded-xl hover:border-primary-600 transition shadow-card flex flex-col items-center text-center group"
          >
            <div class="w-10 h-10 rounded-xl bg-emerald-50 text-semantic-success flex items-center justify-center mb-2 group-hover:scale-105 transition">
              <Gift class="w-5 h-5" />
            </div>
            <span class="text-xs font-bold text-content-primary">Jumat Berkah</span>
            <span class="text-[10px] text-content-muted">Kupon Konsumsi</span>
          </RouterLink>

          <RouterLink
            to="/takmir/donations"
            class="p-4 bg-surface border border-line rounded-xl hover:border-primary-600 transition shadow-card flex flex-col items-center text-center group"
          >
            <div class="w-10 h-10 rounded-xl bg-teal-50 text-teal-700 flex items-center justify-center mb-2 group-hover:scale-105 transition">
              <HeartHandshake class="w-5 h-5" />
            </div>
            <span class="text-xs font-bold text-content-primary">Program Donasi</span>
            <span class="text-[10px] text-content-muted">Target Dana QRIS</span>
          </RouterLink>

          <RouterLink
            to="/takmir/scanner"
            class="p-4 bg-surface border border-line rounded-xl hover:border-primary-600 transition shadow-card flex flex-col items-center text-center group"
          >
            <div class="w-10 h-10 rounded-xl bg-amber-50 text-secondary-600 flex items-center justify-center mb-2 group-hover:scale-105 transition">
              <QrCode class="w-5 h-5" />
            </div>
            <span class="text-xs font-bold text-content-primary">Web Scanner</span>
            <span class="text-[10px] text-content-muted">Presensi 2 Tab</span>
          </RouterLink>

          <RouterLink
            to="/takmir/ledger"
            class="p-4 bg-surface border border-line rounded-xl hover:border-primary-600 transition shadow-card flex flex-col items-center text-center group"
          >
            <div class="w-10 h-10 rounded-xl bg-purple-50 text-purple-700 flex items-center justify-center mb-2 group-hover:scale-105 transition">
              <BookOpen class="w-5 h-5" />
            </div>
            <span class="text-xs font-bold text-content-primary">Buku Kas</span>
            <span class="text-[10px] text-content-muted">Excel / ISAK 35</span>
          </RouterLink>

          <RouterLink
            to="/takmir/roster"
            class="p-4 bg-surface border border-line rounded-xl hover:border-primary-600 transition shadow-card flex flex-col items-center text-center group"
          >
            <div class="w-10 h-10 rounded-xl bg-blue-50 text-blue-700 flex items-center justify-center mb-2 group-hover:scale-105 transition">
              <Users2 class="w-5 h-5" />
            </div>
            <span class="text-xs font-bold text-content-primary">Roster Sholat</span>
            <span class="text-[10px] text-content-muted">Jadwal & Panitia</span>
          </RouterLink>
        </div>
      </div>

      <!-- 2 Columns: Petugas Hari Ini & Kajian Aktif -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <!-- Left: Petugas Sholat Hari Ini -->
        <div class="bg-surface border border-line rounded-2xl p-5 shadow-card">
          <div class="flex items-center justify-between pb-3 mb-3 border-b border-line">
            <div class="flex items-center gap-2">
              <Clock class="w-4 h-4 text-primary-700" />
              <h3 class="text-xs font-bold uppercase tracking-wider text-content-primary">
                Petugas Sholat Hari Ini
              </h3>
            </div>
            <RouterLink to="/takmir/roster" class="text-xs font-semibold text-primary-700 hover:underline">
              Kelola Roster &rarr;
            </RouterLink>
          </div>

          <div v-if="!todayDuties || todayDuties.length === 0" class="text-center py-6 text-xs text-content-secondary">
            Belum ada jadwal imam dan muazin yang diatur untuk hari ini.
          </div>

          <div v-else class="space-y-2">
            <div
              v-for="d in todayDuties"
              :key="d.id"
              class="flex items-center justify-between text-xs py-2 px-3 rounded-lg bg-slate-50 border border-line"
            >
              <div>
                <span class="font-bold uppercase text-primary-800">{{ d.prayer }}</span>
                <span class="text-content-secondary ml-2">Tugas: {{ d.duty }}</span>
              </div>
              <span class="font-semibold text-content-primary">{{ d.user?.name || 'Petugas DKM' }}</span>
            </div>
          </div>
        </div>

        <!-- Right: Kajian Terdekat -->
        <div class="bg-surface border border-line rounded-2xl p-5 shadow-card">
          <div class="flex items-center justify-between pb-3 mb-3 border-b border-line">
            <div class="flex items-center gap-2">
              <CalendarPlus class="w-4 h-4 text-primary-700" />
              <h3 class="text-xs font-bold uppercase tracking-wider text-content-primary">
                Kajian Terjadwal
              </h3>
            </div>
            <RouterLink to="/takmir/events" class="text-xs font-semibold text-primary-700 hover:underline">
              Lihat Semua &rarr;
            </RouterLink>
          </div>

          <div v-if="!upcomingEvents || upcomingEvents.length === 0" class="text-center py-6 text-xs text-content-secondary">
            Belum ada kajian aktif yang dibuat.
          </div>

          <div v-else class="space-y-2.5">
            <div
              v-for="ev in upcomingEvents"
              :key="ev.id"
              class="p-3 bg-slate-50 border border-line rounded-xl text-xs space-y-1"
            >
              <div class="flex items-center justify-between">
                <span class="font-bold text-content-primary">{{ ev.title }}</span>
                <span class="tabular-nums text-content-muted text-[11px]">
                  {{ new Date(ev.starts_at).toLocaleDateString('id-ID', { day: 'numeric', month: 'short' }) }}
                </span>
              </div>
              <p class="text-content-secondary text-[11px]">Narasumber: {{ ev.speaker }}</p>
              <div class="text-[10px] text-content-muted tabular-nums">
                Kuota: {{ ev.registered_count || 0 }} / {{ ev.quota }} jamaah
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </TakmirLayout>
</template>
