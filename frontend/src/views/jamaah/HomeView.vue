<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import {
  Calendar,
  Compass,
  Sparkles,
  MapPin,
  ChevronRight,
  HeartHandshake,
  Users,
  Clock,
  Building2,
  CalendarDays,
} from 'lucide-vue-next'
import JamaahLayout from '@/layouts/JamaahLayout.vue'
import { useLocationStore } from '@/stores/location'
import { prayerService } from '@/services/prayerService'
import { calculateDailyPrayerTimes, calculateNextPrayer, type NextPrayerInfo, type DayPrayerSchedule } from '@/utils/prayer'
import { formatRupiah, formatDistance } from '@/utils/format'
import type { Mosque, EventItem } from '@/types'

const router = useRouter()
const locationStore = useLocationStore()

const nextPrayer = ref<NextPrayerInfo | null>(null)
const todaySchedule = ref<DayPrayerSchedule | null>(null)
const countdownStr = ref('00:00:00')
let countdownTimer: number | null = null

const nearbyMosques = ref<Mosque[]>([])
const nearbyEvents = ref<EventItem[]>([])
const isLoadingFeed = ref(true)
const activeFeedTab = ref<'all' | 'events' | 'donations'>('all')

function updateNextPrayer() {
  const info = calculateNextPrayer(locationStore.lat, locationStore.lng)
  nextPrayer.value = info

  const hrs = Math.floor(info.remainingSeconds / 3600).toString().padStart(2, '0')
  const mins = Math.floor((info.remainingSeconds % 3600) / 60).toString().padStart(2, '0')
  const secs = (info.remainingSeconds % 60).toString().padStart(2, '0')
  countdownStr.value = `${hrs}:${mins}:${secs}`
}

function updateTodaySchedule() {
  todaySchedule.value = calculateDailyPrayerTimes(locationStore.lat, locationStore.lng, new Date())
}

async function loadFeed() {
  try {
    isLoadingFeed.value = true
    const feed = await prayerService.getFeed(
      locationStore.lat,
      locationStore.lng,
      locationStore.radiusKm
    )
    nearbyMosques.value = Array.isArray(feed?.nearby_mosques) ? feed.nearby_mosques : []
    nearbyEvents.value = Array.isArray(feed?.nearby_events) ? feed.nearby_events : []
  } catch (err) {
    console.warn('Gagal memuat feed:', err)
  } finally {
    isLoadingFeed.value = false
  }
}

onMounted(() => {
  updateNextPrayer()
  updateTodaySchedule()
  loadFeed()

  countdownTimer = window.setInterval(() => {
    updateNextPrayer()
  }, 1000)
})

onUnmounted(() => {
  if (countdownTimer) clearInterval(countdownTimer)
})

watch(
  () => [locationStore.lat, locationStore.lng, locationStore.radiusKm],
  () => {
    updateNextPrayer()
    updateTodaySchedule()
    loadFeed()
  }
)
</script>

<template>
  <JamaahLayout>
    <div class="p-4 space-y-4">
      <!-- Emerald Hero Card: Next Prayer & Countdown -->
      <section
        class="bg-gradient-to-br from-primary-800 to-primary-700 text-white rounded-2xl p-5 shadow-card border border-primary-900"
        aria-label="Waktu Sholat Terdekat"
      >
        <div class="flex items-center justify-between text-xs text-emerald-100 mb-2">
          <div class="flex items-center gap-1.5">
            <span class="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"></span>
            <span>Sholat Selanjutnya</span>
          </div>
          <span class="font-medium">{{ locationStore.cityName }}</span>
        </div>

        <div class="flex items-baseline justify-between">
          <div>
            <h2 class="text-2xl font-black tracking-tight">{{ nextPrayer?.name || 'Subuh' }}</h2>
            <p class="text-sm font-semibold text-emerald-200 tabular-nums">Pukul {{ nextPrayer?.time || '04:30' }} WIB</p>
          </div>

          <div class="text-right">
            <p class="text-[11px] text-emerald-200 font-medium">Hitung Mundur Adzan</p>
            <p class="text-xl font-mono font-bold tracking-wider tabular-nums text-white">
              {{ countdownStr }}
            </p>
          </div>
        </div>

        <!-- 5 Daily Prayer Strip -->
        <div class="mt-4 pt-3 border-t border-emerald-600/60 grid grid-cols-5 gap-1 text-center">
          <div
            v-for="p in todaySchedule?.prayers.filter(item => item.key !== 'sunrise')"
            :key="p.key"
            :class="[
              'py-1.5 px-0.5 rounded-lg transition text-xs',
              p.name === nextPrayer?.name
                ? 'bg-white text-primary-900 font-bold shadow-sm'
                : 'text-emerald-100 hover:bg-emerald-600/30 font-medium',
            ]"
          >
            <p class="text-[10px] uppercase tracking-wide">{{ p.name }}</p>
            <p class="text-xs tabular-nums mt-0.5">{{ p.time }}</p>
          </div>
        </div>
      </section>

      <!-- 3 Worship Shortcut Cards -->
      <section class="grid grid-cols-3 gap-2.5" aria-label="Menu Ibadah">
        <!-- Jadwal Sholat -->
        <RouterLink
          to="/ibadah?tab=jadwal"
          class="bg-surface border border-line rounded-xl p-3 flex flex-col items-center text-center hover:border-primary-600 transition shadow-card"
        >
          <div class="w-9 h-9 rounded-xl bg-emerald-50 text-primary-700 flex items-center justify-center mb-1.5 border border-emerald-100">
            <Calendar class="w-5 h-5" />
          </div>
          <span class="text-xs font-bold text-content-primary">Jadwal Sholat</span>
          <span class="text-[10px] text-content-muted">7 Hari</span>
        </RouterLink>

        <!-- Arah Kiblat -->
        <RouterLink
          to="/ibadah?tab=kiblat"
          class="bg-surface border border-line rounded-xl p-3 flex flex-col items-center text-center hover:border-primary-600 transition shadow-card"
        >
          <div class="w-9 h-9 rounded-xl bg-amber-50 text-secondary-600 flex items-center justify-center mb-1.5 border border-amber-100">
            <Compass class="w-5 h-5" />
          </div>
          <span class="text-xs font-bold text-content-primary">Arah Kiblat</span>
          <span class="text-[10px] text-content-muted">Sensor Kompas</span>
        </RouterLink>

        <!-- Dzikir & Tasbih -->
        <RouterLink
          to="/ibadah?tab=dzikir"
          class="bg-surface border border-line rounded-xl p-3 flex flex-col items-center text-center hover:border-primary-600 transition shadow-card"
        >
          <div class="w-9 h-9 rounded-xl bg-purple-50 text-purple-700 flex items-center justify-center mb-1.5 border border-purple-100">
            <Sparkles class="w-5 h-5" />
          </div>
          <span class="text-xs font-bold text-content-primary">Dzikir & Tasbih</span>
          <span class="text-[10px] text-content-muted">Counter 33/100</span>
        </RouterLink>
      </section>

      <!-- Hyperlocal Mosques Slider / List -->
      <section aria-labelledby="nearby-mosques-title">
        <div class="flex items-center justify-between mb-2">
          <div class="flex items-center gap-1.5">
            <Building2 class="w-4 h-4 text-primary-700" />
            <h3 id="nearby-mosques-title" class="text-xs font-bold uppercase tracking-wider text-content-primary">
              Masjid Sekitar ({{ locationStore.radiusKm }} km)
            </h3>
          </div>
          <RouterLink to="/masjid" class="text-xs font-semibold text-primary-700 hover:underline flex items-center gap-0.5">
            <span>Lihat Semua</span>
            <ChevronRight class="w-3.5 h-3.5" />
          </RouterLink>
        </div>

        <div v-if="isLoadingFeed" class="space-y-2">
          <div class="h-16 bg-slate-100 rounded-xl animate-pulse"></div>
          <div class="h-16 bg-slate-100 rounded-xl animate-pulse"></div>
        </div>

        <div v-else-if="nearbyMosques.length === 0" class="p-6 bg-surface border border-line rounded-xl text-center">
          <p class="text-xs text-content-secondary">Belum ada masjid terdaftar dalam radius {{ locationStore.radiusKm }} km.</p>
          <button
            type="button"
            @click="locationStore.setRadius(20)"
            class="mt-2 text-xs font-bold text-primary-700 underline"
          >
            Perluas ke Radius 20 km
          </button>
        </div>

        <div v-else class="space-y-2">
          <RouterLink
            v-for="m in nearbyMosques.slice(0, 3)"
            :key="m.id"
            :to="`/masjid/${m.id}`"
            class="bg-surface border border-line rounded-xl p-3 flex items-center justify-between hover:border-primary-600 transition shadow-card block"
          >
            <div class="flex-1 pr-3">
              <div class="flex items-center gap-2">
                <span class="text-xs font-bold text-content-primary line-clamp-1">{{ m.name }}</span>
                <span
                  v-if="m.status === 'verified'"
                  class="text-[10px] font-semibold text-primary-800 bg-primary-50 px-1.5 py-0.2 rounded border border-primary-200 shrink-0"
                >
                  Terverifikasi DMI
                </span>
              </div>
              <p class="text-[11px] text-content-secondary line-clamp-1 mt-0.5">{{ m.address }}</p>
            </div>

            <div class="text-right shrink-0">
              <span class="text-xs font-bold text-primary-700 tabular-nums">
                {{ formatDistance(m.distance_meters) }}
              </span>
              <span class="block text-[10px] text-content-muted">Jarak</span>
            </div>
          </RouterLink>
        </div>
      </section>

      <!-- Events & Donation Feed -->
      <section aria-labelledby="feed-title">
        <div class="flex items-center justify-between mb-3">
          <div class="flex items-center gap-1.5">
            <CalendarDays class="w-4 h-4 text-primary-700" />
            <h3 id="feed-title" class="text-xs font-bold uppercase tracking-wider text-content-primary">
              Kajian & Kegiatan Terdekat
            </h3>
          </div>
        </div>

        <div v-if="isLoadingFeed" class="space-y-2">
          <div class="h-20 bg-slate-100 rounded-xl animate-pulse"></div>
        </div>

        <div v-else-if="nearbyEvents.length === 0" class="p-6 bg-surface border border-line rounded-xl text-center">
          <p class="text-xs text-content-secondary">Belum ada agenda kajian dalam waktu dekat di sekitar Anda.</p>
        </div>

        <div v-else class="space-y-2.5">
          <div
            v-for="ev in nearbyEvents"
            :key="ev.id"
            class="bg-surface border border-line rounded-xl p-3.5 shadow-card hover:border-primary-600 transition"
          >
            <div class="flex items-center justify-between text-xs text-content-secondary mb-1">
              <span class="font-semibold text-primary-700">{{ ev.mosque?.name || 'Masjid Terdekat' }}</span>
              <span class="tabular-nums font-medium text-[11px]">
                {{ new Date(ev.starts_at).toLocaleDateString('id-ID', { weekday: 'short', day: 'numeric', month: 'short' }) }}
              </span>
            </div>

            <h4 class="text-sm font-bold text-content-primary line-clamp-1">{{ ev.title }}</h4>
            <p class="text-xs text-content-secondary line-clamp-1 mt-0.5">Pemateri: {{ ev.speaker }}</p>

            <div class="mt-3 pt-2.5 border-t border-line flex items-center justify-between">
              <div class="flex items-center gap-1 text-[11px] text-content-secondary">
                <Users class="w-3.5 h-3.5" />
                <span class="tabular-nums">Sisa Kuota: {{ Math.max(0, ev.quota - (ev.registered_count || 0)) }} kursi</span>
              </div>

              <RouterLink
                :to="`/masjid/${ev.mosque_id}?tab=events`"
                class="px-3 py-1 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-lg transition"
              >
                Detail & RSVP
              </RouterLink>
            </div>
          </div>
        </div>
      </section>
    </div>
  </JamaahLayout>
</template>
