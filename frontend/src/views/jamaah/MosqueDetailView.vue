<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter, RouterLink } from 'vue-router'
import {
  ArrowLeft,
  MapPin,
  ExternalLink,
  Calendar,
  HeartHandshake,
  Info,
  Clock,
  Sparkles,
  Users,
  CheckCircle2,
  AlertCircle,
} from 'lucide-vue-next'
import { mosqueService } from '@/services/mosqueService'
import { eventService } from '@/services/eventService'
import { voucherService } from '@/services/voucherService'
import { donationService } from '@/services/donationService'
import { dutyService } from '@/services/dutyService'
import { useAuthStore } from '@/stores/auth'
import { formatRupiah, formatDateTimeIndo } from '@/utils/format'
import { ApiClientError } from '@/services/api'
import type {
  Mosque,
  EventItem,
  DonationCampaign,
  DutyRoster,
  VoucherCampaign,
} from '@/types'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const mosqueId = route.params.id as string
const mosque = ref<Mosque | null>(null)
const activeTab = ref<'info' | 'events' | 'donations'>('info')
const isLoading = ref(true)

// Tab 1: Info & Duty Rosters
const dutyRosters = ref<DutyRoster[]>([])

// Tab 2: Events & Voucher Campaign
const events = ref<EventItem[]>([])
const activeVoucherCampaign = ref<VoucherCampaign | null>(null)
const isClaimingVoucher = ref(false)
const voucherClaimMessage = ref('')
const isRsvpingEventId = ref<string | null>(null)
const rsvpSuccessMessage = ref('')

// Tab 3: Donation Campaigns
const donationCampaigns = ref<DonationCampaign[]>([])

async function loadMosqueData() {
  try {
    isLoading.value = true
    const m = await mosqueService.getMosque(mosqueId)
    mosque.value = m

    // Load Events
    const evList = await eventService.listEvents({
      mosque_id: mosqueId,
      status: 'published',
    })
    const safeEvList = Array.isArray(evList) ? evList : []
    events.value = safeEvList

    // Load Voucher Campaigns (Standalone or Linked to events)
    try {
      const campList = await voucherService.listCampaigns(mosqueId)
      const safeCampList = Array.isArray(campList) ? campList : []
      const active = safeCampList.find((c) => c.status === 'open' || c.status === 'scheduled') || safeCampList[0]
      activeVoucherCampaign.value = active || null
    } catch {
      const evWithVoucher = safeEvList.find((e) => !!e.voucher_campaign)
      if (evWithVoucher && evWithVoucher.voucher_campaign) {
        activeVoucherCampaign.value = {
          ...evWithVoucher.voucher_campaign,
          event: evWithVoucher,
        }
      } else {
        activeVoucherCampaign.value = null
      }
    }

    // Load Duty Rosters
    try {
      const todayStr = new Date().toISOString().split('T')[0]
      const rosters = await dutyService.listDutyRosters(mosqueId, {
        start_date: todayStr,
        end_date: todayStr,
      })
      dutyRosters.value = Array.isArray(rosters) ? rosters : []
    } catch {
      dutyRosters.value = []
    }

    // Load Donation Campaigns
    try {
      const camps = await donationService.listMosqueCampaigns(mosqueId)
      donationCampaigns.value = Array.isArray(camps) ? camps : []
    } catch {
      donationCampaigns.value = []
    }
  } catch (err) {
    console.warn('Gagal memuat detail masjid:', err)
  } finally {
    isLoading.value = false
  }
}

function openMaps() {
  if (!mosque.value) return
  const url = `https://www.google.com/maps/search/?api=1&query=${mosque.value.lat},${mosque.value.lng}`
  window.open(url, '_blank')
}

async function handleRsvp(eventId: string) {
  if (!authStore.isAuthenticated) {
    router.push(`/auth?redirect=/masjid/${mosqueId}?tab=events`)
    return
  }
  try {
    isRsvpingEventId.value = eventId
    rsvpSuccessMessage.value = ''
    await eventService.registerEvent(eventId)
    rsvpSuccessMessage.value = 'Pendaftaran kajian berhasil! Tiket QR tersimpan di menu Tiket Saya.'
    // Refresh event list
    const evList = await eventService.listEvents({ mosque_id: mosqueId, status: 'published' })
    events.value = evList
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      alert(err.message)
    } else {
      alert('Gagal melakukan RSVP kajian.')
    }
  } finally {
    isRsvpingEventId.value = null
  }
}

async function handleClaimVoucher(campaignId: string) {
  if (!authStore.isAuthenticated) {
    router.push(`/auth?redirect=/masjid/${mosqueId}?tab=events`)
    return
  }
  try {
    isClaimingVoucher.value = true
    voucherClaimMessage.value = ''
    const res = await voucherService.claimVoucher(campaignId)
    voucherClaimMessage.value = res.message || 'Kupon Jumat Berkah berhasil diklaim!'
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      alert(err.message)
    } else {
      alert('Gagal mengklaim kupon Jumat Berkah.')
    }
  } finally {
    isClaimingVoucher.value = false
  }
}

onMounted(() => {
  const tab = route.query.tab as string
  if (tab === 'events' || tab === 'donations') {
    activeTab.value = tab
  }
  loadMosqueData()
})
</script>

<template>
  <div class="min-h-screen bg-page flex justify-center">
    <div class="w-full max-w-md min-h-screen bg-surface border-x border-line flex flex-col pb-12">
      <!-- Top Bar -->
      <header class="sticky top-0 z-30 bg-surface/95 backdrop-blur border-b border-line px-4 py-3 flex items-center justify-between">
        <button
          type="button"
          @click="router.back()"
          class="p-1 rounded-lg text-content-secondary hover:text-content-primary transition"
          aria-label="Kembali"
        >
          <ArrowLeft class="w-5 h-5" />
        </button>

        <h1 class="text-sm font-bold text-content-primary truncate max-w-[220px]">
          {{ mosque?.name || 'Profil Masjid' }}
        </h1>

        <div class="w-6"></div>
      </header>

      <div v-if="isLoading" class="p-6 space-y-4">
        <div class="h-28 bg-slate-100 rounded-2xl animate-pulse"></div>
        <div class="h-10 bg-slate-100 rounded-xl animate-pulse"></div>
        <div class="h-40 bg-slate-100 rounded-2xl animate-pulse"></div>
      </div>

      <div v-else-if="mosque" class="flex-1 flex flex-col">
        <!-- Header Profile Card -->
        <div class="p-5 border-b border-line bg-gradient-to-b from-slate-50 to-white">
          <div class="flex items-center gap-2 mb-1.5">
            <span
              v-if="mosque.status === 'verified'"
              class="text-xs font-bold text-primary-800 bg-primary-50 px-2.5 py-0.5 rounded-full border border-primary-200"
            >
              Terverifikasi DMI
            </span>
          </div>

          <h2 class="text-xl font-black text-content-primary leading-tight">{{ mosque.name }}</h2>
          <p class="text-xs text-content-secondary mt-1 flex items-start gap-1">
            <MapPin class="w-3.5 h-3.5 text-primary-700 shrink-0 mt-0.5" />
            <span>{{ mosque.address }}</span>
          </p>

          <!-- Single Primary Action: Buka Peta -->
          <div class="mt-4">
            <button
              type="button"
              @click="openMaps"
              class="w-full py-2.5 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl shadow-sm transition flex items-center justify-center gap-2"
            >
              <ExternalLink class="w-4 h-4" />
              <span>Buka Petunjuk Arah Peta</span>
            </button>
          </div>
        </div>

        <!-- 3 Content Tabs -->
        <div class="border-b border-line bg-slate-50 px-4 pt-2">
          <div class="grid grid-cols-3 gap-1 text-xs font-bold">
            <button
              type="button"
              @click="activeTab = 'info'"
              :class="[
                'py-2.5 border-b-2 transition text-center',
                activeTab === 'info'
                  ? 'border-primary-700 text-primary-800'
                  : 'border-transparent text-content-secondary hover:text-content-primary',
              ]"
            >
              Info & Jadwal
            </button>

            <button
              type="button"
              @click="activeTab = 'events'"
              :class="[
                'py-2.5 border-b-2 transition text-center',
                activeTab === 'events'
                  ? 'border-primary-700 text-primary-800'
                  : 'border-transparent text-content-secondary hover:text-content-primary',
              ]"
            >
              Kajian Aktif
            </button>

            <button
              type="button"
              @click="activeTab = 'donations'"
              :class="[
                'py-2.5 border-b-2 transition text-center',
                activeTab === 'donations'
                  ? 'border-primary-700 text-primary-800'
                  : 'border-transparent text-content-secondary hover:text-content-primary',
              ]"
            >
              Donasi & QRIS
            </button>
          </div>
        </div>

        <!-- Tab 1: Info & Jadwal Sholat/Petugas -->
        <div v-if="activeTab === 'info'" class="p-4 space-y-4">
          <!-- Petugas Sholat Hari Ini -->
          <div class="bg-surface border border-line rounded-xl p-4 shadow-card">
            <div class="flex items-center gap-1.5 pb-2 mb-3 border-b border-line">
              <Clock class="w-4 h-4 text-primary-700" />
              <h3 class="text-xs font-bold text-content-primary uppercase tracking-wider">
                Roster Petugas Sholat Hari Ini
              </h3>
            </div>

            <div v-if="dutyRosters.length === 0" class="text-xs text-content-secondary text-center py-2">
              Jadwal imam dan muazin hari ini belum diatur oleh takmir.
            </div>

            <div v-else class="space-y-2">
              <div
                v-for="d in dutyRosters"
                :key="d.id"
                class="flex items-center justify-between text-xs py-1.5 border-b border-line last:border-0"
              >
                <div>
                  <span class="font-bold uppercase text-primary-700">{{ d.prayer }}</span>
                  <span class="text-content-secondary ml-2">({{ d.duty }})</span>
                </div>
                <span class="font-semibold text-content-primary">{{ d.user?.name || 'Petugas DKM' }}</span>
              </div>
            </div>
          </div>

          <!-- Legalitas KYC & QRIS Info -->
          <div class="bg-surface border border-line rounded-xl p-4 shadow-card text-xs space-y-2">
            <h3 class="font-bold text-content-primary">Legalitas & Rekening Resmi</h3>
            <p class="text-content-secondary leading-relaxed">
              Masjid ini terdaftar pada sistem Pengurus DMI setempat dan memiliki identitas QRIS terverifikasi perbankan nasional.
            </p>
            <div v-if="mosque.qris_ref" class="p-2.5 bg-slate-50 rounded-lg border border-line">
              <span class="text-content-muted block text-[10px]">Referensi QRIS Nasional (NMID):</span>
              <span class="font-mono font-bold text-content-primary tabular-nums">{{ mosque.qris_ref }}</span>
            </div>
          </div>
        </div>

        <!-- Tab 2: Kajian Aktif & Flash Claim Jumat Berkah -->
        <div v-else-if="activeTab === 'events'" class="p-4 space-y-4">
          <!-- Banner Flash Claim Kupon Jumat Berkah -->
          <div
            v-if="activeVoucherCampaign"
            class="bg-gradient-to-r from-amber-500 to-amber-600 text-white rounded-2xl p-4 shadow-md border border-amber-600"
          >
            <div class="flex items-center justify-between text-xs mb-1">
              <span class="font-bold uppercase tracking-wider bg-white/20 px-2 py-0.5 rounded text-[10px]">
                Flash Claim : Jumat Berkah
              </span>
              <span class="tabular-nums text-amber-100 font-semibold">
                Sisa {{ Math.max(0, activeVoucherCampaign.quota_total - activeVoucherCampaign.quota_claimed) }} Porsi
              </span>
            </div>

            <h3 class="text-base font-black mt-1">{{ activeVoucherCampaign.title || 'Konsumsi Gratis Jamaah' }}</h3>
            <p class="text-xs text-amber-100 mt-0.5">
              {{ activeVoucherCampaign.sponsor_name ? `Sponsor: ${activeVoucherCampaign.sponsor_name}. ` : '' }}Klaim kupon makan siang gratis setelah sholat Jumat / kajian.
            </p>

            <div v-if="voucherClaimMessage" class="mt-2 p-2 rounded bg-white text-emerald-800 text-xs font-bold flex items-center gap-1.5">
              <CheckCircle2 class="w-4 h-4 text-semantic-success" />
              <span>{{ voucherClaimMessage }}</span>
            </div>

            <button
              v-else
              type="button"
              @click="handleClaimVoucher(activeVoucherCampaign.id)"
              :disabled="isClaimingVoucher || activeVoucherCampaign.quota_total <= activeVoucherCampaign.quota_claimed"
              class="mt-3 w-full py-2 bg-white hover:bg-amber-50 text-amber-900 font-black text-xs rounded-xl shadow transition disabled:opacity-50"
            >
              {{ isClaimingVoucher ? 'Memproses Klaim...' : 'Klaim 1 Kupon Sekarang' }}
            </button>
          </div>

          <!-- RSVP Feedback Banner -->
          <div v-if="rsvpSuccessMessage" class="p-3 bg-emerald-50 border border-emerald-200 rounded-xl text-xs text-primary-800 flex items-center gap-2">
            <CheckCircle2 class="w-4 h-4 text-semantic-success shrink-0" />
            <span>{{ rsvpSuccessMessage }}</span>
          </div>

          <!-- Active Events List -->
          <div class="space-y-3">
            <h3 class="text-xs font-bold text-content-primary uppercase tracking-wider">
              Daftar Kajian Terjadwal
            </h3>

            <div v-if="events.length === 0" class="p-6 bg-surface border border-line rounded-xl text-center">
              <p class="text-xs text-content-secondary">Belum ada kajian aktif yang dijadwalkan.</p>
            </div>

            <div
              v-for="ev in events"
              :key="ev.id"
              class="bg-surface border border-line rounded-xl p-4 shadow-card space-y-2"
            >
              <div class="flex items-center justify-between text-xs text-content-secondary">
                <span class="font-bold text-primary-700">Kajian Majelis</span>
                <span class="tabular-nums font-semibold">{{ formatDateTimeIndo(ev.starts_at) }}</span>
              </div>

              <h4 class="text-sm font-bold text-content-primary">{{ ev.title }}</h4>
              <p class="text-xs text-content-secondary">Narasumber: {{ ev.speaker }}</p>

              <div class="pt-2 border-t border-line flex items-center justify-between">
                <div class="flex items-center gap-1 text-[11px] text-content-secondary">
                  <Users class="w-3.5 h-3.5" />
                  <span class="tabular-nums">
                    Sisa Kuota: {{ Math.max(0, ev.quota - (ev.registered_count || 0)) }} kursi
                  </span>
                </div>

                <button
                  type="button"
                  @click="handleRsvp(ev.id)"
                  :disabled="isRsvpingEventId === ev.id || (ev.quota - (ev.registered_count || 0)) <= 0"
                  class="px-4 py-1.5 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-lg transition disabled:opacity-50"
                >
                  {{ isRsvpingEventId === ev.id ? 'Memproses...' : 'RSVP Sekarang' }}
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Tab 3: Kampanye Donasi & QRIS -->
        <div v-else class="p-4 space-y-4">
          <div class="p-3 bg-emerald-50 border border-emerald-200 rounded-xl text-xs text-primary-900 leading-relaxed">
            <span class="font-bold">100% Donasi Langsung Masuk ke QRIS Resmi Masjid</span>
            <p class="mt-0.5">Tidak ada potongan pihak ketiga. Semua dana langsung disalurkan ke kas operasional masjid.</p>
          </div>

          <div v-if="donationCampaigns.length === 0" class="p-8 bg-surface border border-line rounded-xl text-center">
            <HeartHandshake class="w-10 h-10 text-content-muted mx-auto mb-2" />
            <h3 class="text-xs font-bold text-content-primary">Donasi Umum Terbuka</h3>
            <p class="text-xs text-content-secondary mt-1">Salurkan donasi operasional masjid melalui QRIS resmi.</p>
            <RouterLink
              :to="`/donasi?mosque=${mosque.id}`"
              class="mt-4 inline-block px-5 py-2 bg-primary-700 text-white font-bold text-xs rounded-xl shadow-sm hover:bg-primary-800 transition"
            >
              Donasi Kas Masjid Sekarang
            </RouterLink>
          </div>

          <div v-else class="space-y-3">
            <div
              v-for="camp in donationCampaigns"
              :key="camp.id"
              class="bg-surface border border-line rounded-xl p-4 shadow-card space-y-2.5"
            >
              <h4 class="text-sm font-bold text-content-primary">{{ camp.title }}</h4>

              <div class="flex justify-between text-xs text-content-secondary">
                <span>Terkumpul:</span>
                <span class="font-bold text-primary-700 tabular-nums">{{ formatRupiah(camp.collected_amount) }}</span>
              </div>

              <!-- Progress Bar -->
              <div class="w-full h-1.5 bg-slate-100 rounded-full overflow-hidden border border-line">
                <div
                  class="h-full bg-primary-600 rounded-full"
                  :style="{
                    width: `${Math.min(100, Math.max(0, (camp.collected_amount / camp.target_amount) * 100))}%`,
                  }"
                ></div>
              </div>

              <div class="flex justify-between items-center pt-2">
                <span class="text-[11px] text-content-muted tabular-nums">
                  Target: {{ formatRupiah(camp.target_amount) }}
                </span>

                <RouterLink
                  :to="`/donasi?campaign=${camp.id}&mosque=${mosque.id}`"
                  class="px-4 py-1.5 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-lg transition"
                >
                  Donasi Sekarang
                </RouterLink>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
