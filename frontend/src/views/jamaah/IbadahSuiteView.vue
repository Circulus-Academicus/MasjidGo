<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Calendar,
  Compass,
  Sparkles,
  ArrowLeft,
  RotateCcw,
  Plus,
  CheckCircle,
  HelpCircle,
  Sun,
  Moon,
} from 'lucide-vue-next'
import { useLocationStore } from '@/stores/location'
import {
  calculateWeeklyPrayerTimes,
  calculateQibla,
  type DayPrayerSchedule,
} from '@/utils/prayer'
import { prayerService } from '@/services/prayerService'
import type { DzikirItem } from '@/types'

const route = useRoute()
const router = useRouter()
const locationStore = useLocationStore()

const activeTab = ref<'jadwal' | 'kiblat' | 'dzikir'>('jadwal')

// 1. Jadwal Sholat 7 Hari
const weeklySchedule = ref<DayPrayerSchedule[]>([])

// 2. Kompas Kiblat
const qiblaAngle = ref(295)
const deviceHeading = ref<number | null>(null)
const compassSupported = ref(true)
const showCalibrationModal = ref(false)

// 3. Dzikir & Tasbih
const dzikirSlot = ref<'pagi' | 'petang'>('pagi')
const dzikirItems = ref<DzikirItem[]>([])
const currentTasbihTarget = ref<33 | 100>(33)
const tasbihCount = ref(0)
const tasbihCycles = ref(0)

function loadWeeklySchedule() {
  weeklySchedule.value = calculateWeeklyPrayerTimes(locationStore.lat, locationStore.lng)
}

function loadQibla() {
  qiblaAngle.value = calculateQibla(locationStore.lat, locationStore.lng)
}

function handleOrientation(e: DeviceOrientationEvent) {
  // webkitCompassHeading for iOS, alpha for Android
  const webkitHeading = (e as unknown as { webkitCompassHeading?: number }).webkitCompassHeading
  if (webkitHeading !== undefined && webkitHeading !== null) {
    deviceHeading.value = Math.round(webkitHeading)
  } else if (e.alpha !== null && e.alpha !== undefined) {
    deviceHeading.value = Math.round(360 - e.alpha)
  }
}

async function startCompass() {
  loadQibla()
  if (typeof window !== 'undefined' && 'DeviceOrientationEvent' in window) {
    // Request permission on iOS 13+
    const reqPermission = (DeviceOrientationEvent as unknown as {
      requestPermission?: () => Promise<'granted' | 'denied'>
    }).requestPermission

    if (typeof reqPermission === 'function') {
      try {
        const resp = await reqPermission()
        if (resp === 'granted') {
          window.addEventListener('deviceorientation', handleOrientation, true)
        }
      } catch {
        compassSupported.value = false
      }
    } else {
      window.addEventListener('deviceorientation', handleOrientation, true)
    }
  } else {
    compassSupported.value = false
  }
}

async function loadDzikir() {
  try {
    const res = await prayerService.getDzikir(dzikirSlot.value)
    dzikirItems.value = res.items || []
  } catch {
    // Fallback offline dzikir
    dzikirItems.value = [
      {
        title: 'Ayat Kursi',
        arabic: 'اللَّهُ لَا إِلَهَ إِلَّا هُوَ الْحَيُّ الْقَيُّومُ...',
        translation: 'Allah, tidak ada tuhan selain Dia. Yang Mahahidup, yang terus-menerus mengurus makhluk-Nya...',
        count: 1,
      },
      {
        title: 'Sayyidul Istighfar',
        arabic: 'اللَّهُمَّ أَنْتَ رَبِّي لَا إِلَهَ إِلَّا أَنْتَ...',
        translation: 'Ya Allah, Engkau adalah Tuhanku, tidak ada tuhan selain Engkau...',
        count: 1,
      },
    ]
  }
}

function incrementTasbih() {
  tasbihCount.value += 1
  if (tasbihCount.value >= currentTasbihTarget.value) {
    tasbihCycles.value += 1
    tasbihCount.value = 0
    // Optional device vibration affordance
    if (typeof navigator !== 'undefined' && navigator.vibrate) {
      navigator.vibrate(50)
    }
  }
}

function resetTasbih() {
  tasbihCount.value = 0
  tasbihCycles.value = 0
}

onMounted(() => {
  const tabParam = route.query.tab as string
  if (tabParam === 'kiblat' || tabParam === 'dzikir') {
    activeTab.value = tabParam
  }

  loadWeeklySchedule()
  startCompass()
  loadDzikir()
})

onUnmounted(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('deviceorientation', handleOrientation, true)
  }
})

watch(
  () => route.query.tab,
  (val) => {
    if (val === 'jadwal' || val === 'kiblat' || val === 'dzikir') {
      activeTab.value = val
    }
  }
)

watch(
  () => dzikirSlot.value,
  () => {
    loadDzikir()
  }
)
</script>

<template>
  <div class="min-h-screen bg-page flex justify-center">
    <div class="w-full max-w-md min-h-screen bg-surface border-x border-line flex flex-col pb-8">
      <!-- Top Header -->
      <header class="sticky top-0 z-30 bg-surface/95 backdrop-blur border-b border-line px-4 py-3 flex items-center justify-between">
        <button
          type="button"
          @click="router.back()"
          class="p-1 rounded-lg text-content-secondary hover:text-content-primary transition"
          aria-label="Kembali"
        >
          <ArrowLeft class="w-5 h-5" />
        </button>

        <h1 class="text-sm font-bold text-content-primary">Suite Ibadah Offline-First</h1>

        <div class="w-6"></div>
      </header>

      <!-- Segmented Navigation Tabs -->
      <div class="p-3 border-b border-line bg-slate-50">
        <div class="grid grid-cols-3 p-1 bg-slate-200/80 rounded-xl text-xs font-bold border border-line">
          <button
            type="button"
            @click="activeTab = 'jadwal'"
            :class="[
              'py-2 rounded-lg transition flex items-center justify-center gap-1.5',
              activeTab === 'jadwal' ? 'bg-white text-primary-800 shadow-sm' : 'text-content-secondary hover:text-content-primary',
            ]"
          >
            <Calendar class="w-3.5 h-3.5" />
            <span>Jadwal Sholat</span>
          </button>

          <button
            type="button"
            @click="activeTab = 'kiblat'"
            :class="[
              'py-2 rounded-lg transition flex items-center justify-center gap-1.5',
              activeTab === 'kiblat' ? 'bg-white text-secondary-800 shadow-sm' : 'text-content-secondary hover:text-content-primary',
            ]"
          >
            <Compass class="w-3.5 h-3.5" />
            <span>Kiblat</span>
          </button>

          <button
            type="button"
            @click="activeTab = 'dzikir'"
            :class="[
              'py-2 rounded-lg transition flex items-center justify-center gap-1.5',
              activeTab === 'dzikir' ? 'bg-white text-purple-800 shadow-sm' : 'text-content-secondary hover:text-content-primary',
            ]"
          >
            <Sparkles class="w-3.5 h-3.5" />
            <span>Dzikir</span>
          </button>
        </div>
      </div>

      <!-- Tab 1: Jadwal Sholat 7 Hari -->
      <div v-if="activeTab === 'jadwal'" class="p-4 space-y-3">
        <div class="p-3 bg-emerald-50 border border-emerald-200 rounded-xl text-xs text-primary-900 flex items-center justify-between">
          <div>
            <p class="font-bold">Kalkulasi Mandiri Berbasis Koordinat (Adhan)</p>
            <p class="text-[11px] text-emerald-800 mt-0.5">Bekerja penuh secara offline tanpa kuota internet.</p>
          </div>
          <span class="text-[10px] font-bold px-2 py-0.5 rounded bg-emerald-200 text-primary-900">Offline Ready</span>
        </div>

        <div
          v-for="day in weeklySchedule"
          :key="day.date"
          class="bg-surface border border-line rounded-xl p-3 shadow-card"
        >
          <div class="flex items-center justify-between pb-2 mb-2 border-b border-line text-xs">
            <span class="font-bold text-content-primary">{{ day.dayLabel }}</span>
            <span class="text-content-secondary tabular-nums">{{ day.date }}</span>
          </div>

          <div class="grid grid-cols-6 gap-1 text-center">
            <div
              v-for="p in day.prayers"
              :key="p.key"
              class="p-1 rounded bg-slate-50 border border-line text-[11px]"
            >
              <p class="text-[10px] text-content-secondary font-medium">{{ p.name }}</p>
              <p class="font-bold text-content-primary tabular-nums mt-0.5">{{ p.time }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Tab 2: Kompas Kiblat -->
      <div v-else-if="activeTab === 'kiblat'" class="p-6 flex flex-col items-center text-center">
        <div class="text-xs text-content-secondary mb-1">Sudut Arah Kiblat dari Lokasi Anda:</div>
        <div class="text-3xl font-black text-secondary-600 tabular-nums">
          {{ qiblaAngle }}&deg;
        </div>
        <p class="text-xs font-semibold text-content-secondary">Arah Barat Laut (Makkah al-Mukarramah)</p>

        <!-- Interactive Compass Disc -->
        <div class="my-8 relative w-64 h-64 rounded-full border-4 border-line bg-slate-50 flex items-center justify-center shadow-lg">
          <!-- Compass Rose Dial (rotates with device heading) -->
          <div
            class="absolute inset-2 rounded-full border border-dashed border-slate-300 transition-transform duration-300"
            :style="{
              transform: `rotate(${deviceHeading !== null ? -deviceHeading : 0}deg)`,
            }"
          >
            <!-- Cardinal Points -->
            <span class="absolute top-1 left-1/2 -translate-x-1/2 font-bold text-xs text-semantic-danger">U</span>
            <span class="absolute right-1 top-1/2 -translate-y-1/2 font-bold text-xs text-slate-500">T</span>
            <span class="absolute bottom-1 left-1/2 -translate-x-1/2 font-bold text-xs text-slate-500">S</span>
            <span class="absolute left-1 top-1/2 -translate-y-1/2 font-bold text-xs text-slate-500">B</span>

            <!-- Kaaba Pointer Icon inside Disc -->
            <div
              class="absolute inset-0 flex items-start justify-center pt-5 transition-transform"
              :style="{ transform: `rotate(${qiblaAngle}deg)` }"
            >
              <div class="w-7 h-7 bg-primary-700 text-white rounded flex items-center justify-center shadow-md font-bold text-[10px]">
                KA'BAH
              </div>
            </div>
          </div>

          <!-- Center Axis -->
          <div class="w-4 h-4 rounded-full bg-slate-800 z-10 border-2 border-white shadow"></div>
        </div>

        <!-- Sensor Status -->
        <div class="w-full max-w-xs p-3 bg-slate-50 border border-line rounded-xl text-xs space-y-1">
          <div class="flex justify-between">
            <span class="text-content-secondary">Heading Sensor Perangkat:</span>
            <span class="font-bold tabular-nums">
              {{ deviceHeading !== null ? `${deviceHeading}°` : 'Kalibrasi...' }}
            </span>
          </div>
          <button
            type="button"
            @click="showCalibrationModal = true"
            class="text-primary-700 font-bold underline flex items-center justify-center gap-1 mx-auto mt-2"
          >
            <HelpCircle class="w-3.5 h-3.5" />
            <span>Panduan Kalibrasi Sensor Gerak</span>
          </button>
        </div>
      </div>

      <!-- Tab 3: Dzikir & Tasbih Digital -->
      <div v-else class="p-4 space-y-5">
        <!-- Dzikir Morning/Evening Selector -->
        <div class="flex items-center justify-between pb-2 border-b border-line">
          <span class="text-xs font-bold text-content-primary">Pilihan Waktu Dzikir</span>
          <div class="flex gap-1">
            <button
              type="button"
              @click="dzikirSlot = 'pagi'"
              :class="[
                'px-3 py-1 rounded-lg text-xs font-semibold flex items-center gap-1 transition',
                dzikirSlot === 'pagi' ? 'bg-amber-100 text-amber-900 border border-amber-300' : 'bg-slate-100 text-content-secondary',
              ]"
            >
              <Sun class="w-3.5 h-3.5" />
              <span>Pagi</span>
            </button>
            <button
              type="button"
              @click="dzikirSlot = 'petang'"
              :class="[
                'px-3 py-1 rounded-lg text-xs font-semibold flex items-center gap-1 transition',
                dzikirSlot === 'petang' ? 'bg-purple-100 text-purple-900 border border-purple-300' : 'bg-slate-100 text-content-secondary',
              ]"
            >
              <Moon class="w-3.5 h-3.5" />
              <span>Petang</span>
            </button>
          </div>
        </div>

        <!-- Digital Tasbih Counter Card -->
        <div class="bg-gradient-to-br from-slate-900 to-slate-800 text-white rounded-2xl p-5 shadow-xl text-center">
          <div class="flex items-center justify-between text-xs text-slate-300 mb-2">
            <span>Tasbih Digital</span>
            <div class="flex gap-1.5">
              <button
                type="button"
                @click="currentTasbihTarget = 33"
                :class="[
                  'px-2 py-0.5 rounded text-[11px] font-bold tabular-nums',
                  currentTasbihTarget === 33 ? 'bg-primary-600 text-white' : 'bg-slate-700 text-slate-300',
                ]"
              >
                Target 33
              </button>
              <button
                type="button"
                @click="currentTasbihTarget = 100"
                :class="[
                  'px-2 py-0.5 rounded text-[11px] font-bold tabular-nums',
                  currentTasbihTarget === 100 ? 'bg-primary-600 text-white' : 'bg-slate-700 text-slate-300',
                ]"
              >
                Target 100
              </button>
            </div>
          </div>

          <div class="my-4">
            <span class="text-6xl font-black font-mono tracking-wider tabular-nums">
              {{ tasbihCount }}
            </span>
            <span class="text-xs text-slate-400 block mt-1 tabular-nums">
              Siklus Selesai: {{ tasbihCycles }} putaran (Target {{ currentTasbihTarget }})
            </span>
          </div>

          <div class="flex gap-3 justify-center">
            <button
              type="button"
              @click="incrementTasbih"
              class="flex-1 py-4 bg-primary-600 hover:bg-primary-500 active:scale-95 text-white font-black text-lg rounded-xl transition flex items-center justify-center gap-2 shadow-lg"
            >
              <Plus class="w-6 h-6" />
              <span>Hitung (+1)</span>
            </button>

            <button
              type="button"
              @click="resetTasbih"
              class="px-4 py-4 bg-slate-700 hover:bg-slate-600 text-slate-200 rounded-xl transition"
              aria-label="Atur Ulang Hitungan"
            >
              <RotateCcw class="w-5 h-5" />
            </button>
          </div>
        </div>

        <!-- Dzikir List Cards -->
        <div class="space-y-3">
          <h3 class="text-xs font-bold text-content-secondary uppercase tracking-wider">
            Bacaan Dzikir {{ dzikirSlot === 'pagi' ? 'Pagi' : 'Petang' }}
          </h3>

          <div
            v-for="(item, idx) in dzikirItems"
            :key="idx"
            class="bg-surface border border-line rounded-xl p-4 shadow-card space-y-2"
          >
            <div class="flex items-center justify-between">
              <h4 class="text-xs font-bold text-content-primary">{{ item.title }}</h4>
              <span class="text-[10px] font-bold px-2 py-0.5 bg-slate-100 text-content-secondary rounded border border-line tabular-nums">
                Dibaca {{ item.count }}x
              </span>
            </div>

            <p class="text-right text-lg font-serif leading-loose text-content-primary pt-1" dir="rtl">
              {{ item.arabic }}
            </p>

            <p class="text-xs text-content-secondary italic pt-1 border-t border-line">
              "{{ item.translation }}"
            </p>
          </div>
        </div>
      </div>

      <!-- Calibration Guide Modal -->
      <div
        v-if="showCalibrationModal"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60"
        role="dialog"
        aria-modal="true"
      >
        <div class="bg-surface rounded-2xl border border-line max-w-sm w-full p-5 shadow-2xl text-center">
          <h3 class="text-sm font-bold text-content-primary">Panduan Kalibrasi Kompas</h3>
          <p class="text-xs text-content-secondary mt-2 leading-relaxed">
            Pegang ponsel Anda dan gerakkan membentuk angka delapan (&infin;) di udara sebanyak 3-4 kali untuk mengkalibrasi sensor magnetometer perangkat dari gangguan logam.
          </p>
          <button
            type="button"
            @click="showCalibrationModal = false"
            class="mt-5 w-full py-2 bg-primary-700 text-white text-xs font-bold rounded-xl hover:bg-primary-800 transition"
          >
            Saya Mengerti
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
