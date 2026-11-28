<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import {
  ShieldCheck,
  ShieldAlert,
  Building2,
  Webhook,
  AlertTriangle,
  ArrowRight,
  Clock,
  Flag,
} from 'lucide-vue-next'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { adminService } from '@/services/adminService'
import { mosqueService } from '@/services/mosqueService'
import { formatDateTimeIndo } from '@/utils/format'
import type { MosqueVerification, Mosque, WebhookEvent, EventItem } from '@/types'

const kycQueue = ref<MosqueVerification[]>([])
const verifiedMosquesCount = ref(0)
const failedWebhooksCount = ref(0)
const moderationEvents = ref<EventItem[]>([])
const isLoading = ref(true)

async function loadDashboardData() {
  try {
    isLoading.value = true
    const [verifs, mosques, webhooks, events] = await Promise.all([
      adminService.listKycQueue('submitted').catch(() => []),
      mosqueService.listMosques().catch(() => []),
      adminService.listWebhooks({ status: 'failed' }).catch(() => []),
      adminService.listEventsForModeration().catch(() => []),
    ])

    const safeVerifs = Array.isArray(verifs) ? verifs : []
    const safeMosques = Array.isArray(mosques) ? mosques : []
    const safeWebhooks = Array.isArray(webhooks) ? webhooks : []
    const safeEvents = Array.isArray(events) ? events : []

    kycQueue.value = safeVerifs
    verifiedMosquesCount.value = safeMosques.filter((m) => m.status === 'verified').length
    failedWebhooksCount.value = safeWebhooks.length
    moderationEvents.value = safeEvents
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  loadDashboardData()
})
</script>

<template>
  <AdminLayout>
    <div class="space-y-6">
      <div>
        <h2 class="text-xl font-black text-content-primary">Dashboard Tata Kelola Nasional</h2>
        <p class="text-xs text-content-secondary mt-0.5">
          Monitoring verifikasi KYC takmir, kepatuhan kajian majelis, direktori masjid, dan keandalan webhook transaksi.
        </p>
      </div>

      <!-- 4 Kartu KPI Interaktif Sejajar -->
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <!-- KPI 1: Antrean KYC Menunggu -->
        <RouterLink
          to="/admin/kyc"
          class="bg-surface border border-line rounded-2xl p-5 shadow-card hover:border-amber-400 hover:shadow-md transition flex items-center justify-between group"
        >
          <div>
            <span class="text-xs font-bold text-content-secondary uppercase tracking-wider block">
              Antrean KYC
            </span>
            <span class="text-3xl font-black text-amber-600 tabular-nums block mt-2">
              {{ kycQueue.length }}
            </span>
            <span class="text-[11px] text-content-muted mt-1 inline-flex items-center gap-1 group-hover:text-amber-700">
              <span>Buka antrean SK</span>
              <ArrowRight class="w-3 h-3 group-hover:translate-x-0.5 transition" />
            </span>
          </div>
          <div class="w-12 h-12 rounded-2xl bg-amber-50 border border-amber-200 text-amber-700 flex items-center justify-center group-hover:scale-105 transition">
            <Clock class="w-6 h-6" />
          </div>
        </RouterLink>

        <!-- KPI 2: Moderasi Kajian & Dakwah -->
        <RouterLink
          to="/admin/moderation"
          class="bg-surface border border-line rounded-2xl p-5 shadow-card hover:border-blue-400 hover:shadow-md transition flex items-center justify-between group"
        >
          <div>
            <span class="text-xs font-bold text-content-secondary uppercase tracking-wider block">
              Moderasi Kajian
            </span>
            <span class="text-3xl font-black text-blue-700 tabular-nums block mt-2">
              {{ moderationEvents.length }}
            </span>
            <span class="text-[11px] text-content-muted mt-1 inline-flex items-center gap-1 group-hover:text-blue-700">
              <span>Pengawasan konten</span>
              <ArrowRight class="w-3 h-3 group-hover:translate-x-0.5 transition" />
            </span>
          </div>
          <div class="w-12 h-12 rounded-2xl bg-blue-50 border border-blue-200 text-blue-700 flex items-center justify-center group-hover:scale-105 transition">
            <ShieldAlert class="w-6 h-6" />
          </div>
        </RouterLink>

        <!-- KPI 3: Total Masjid Terverifikasi -->
        <RouterLink
          to="/admin/mosques"
          class="bg-surface border border-line rounded-2xl p-5 shadow-card hover:border-emerald-400 hover:shadow-md transition flex items-center justify-between group"
        >
          <div>
            <span class="text-xs font-bold text-content-secondary uppercase tracking-wider block">
              Masjid Terverifikasi
            </span>
            <span class="text-3xl font-black text-semantic-success tabular-nums block mt-2">
              {{ verifiedMosquesCount }}
            </span>
            <span class="text-[11px] text-content-muted mt-1 inline-flex items-center gap-1 group-hover:text-emerald-700">
              <span>Direktori masjid</span>
              <ArrowRight class="w-3 h-3 group-hover:translate-x-0.5 transition" />
            </span>
          </div>
          <div class="w-12 h-12 rounded-2xl bg-emerald-50 border border-emerald-200 text-primary-700 flex items-center justify-center group-hover:scale-105 transition">
            <Building2 class="w-6 h-6" />
          </div>
        </RouterLink>

        <!-- KPI 4: Webhook Pembayaran Gagal -->
        <RouterLink
          to="/admin/webhooks"
          class="bg-surface border border-line rounded-2xl p-5 shadow-card hover:border-red-400 hover:shadow-md transition flex items-center justify-between group"
        >
          <div>
            <span class="text-xs font-bold text-content-secondary uppercase tracking-wider block">
              Webhook Gagal
            </span>
            <span class="text-3xl font-black text-semantic-danger tabular-nums block mt-2">
              {{ failedWebhooksCount }}
            </span>
            <span class="text-[11px] text-content-muted mt-1 inline-flex items-center gap-1 group-hover:text-semantic-danger">
              <span>Inspeksi & replay</span>
              <ArrowRight class="w-3 h-3 group-hover:translate-x-0.5 transition" />
            </span>
          </div>
          <div class="w-12 h-12 rounded-2xl bg-red-50 border border-red-200 text-semantic-danger flex items-center justify-center group-hover:scale-105 transition">
            <AlertTriangle class="w-6 h-6" />
          </div>
        </RouterLink>
      </div>

      <!-- Akses Cepat Tata Kelola Nasional (Quick Navigation Grid) -->
      <div>
        <h3 class="text-xs font-bold uppercase tracking-wider text-content-secondary mb-3">
          Akses Cepat Tata Kelola Nasional
        </h3>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
          <RouterLink
            to="/admin/kyc"
            class="p-4 bg-surface border border-line rounded-2xl hover:border-primary-600 transition shadow-card flex items-start gap-3.5 group"
          >
            <div class="w-10 h-10 rounded-xl bg-amber-50 text-amber-700 flex items-center justify-center shrink-0 border border-amber-200 group-hover:scale-105 transition">
              <ShieldCheck class="w-5 h-5" />
            </div>
            <div>
              <span class="text-xs font-bold text-content-primary block">Verifikasi KYC Takmir</span>
              <span class="text-[11px] text-content-secondary block mt-0.5">Tinjau berkas SK Takmir & legalitas DMI</span>
            </div>
          </RouterLink>

          <RouterLink
            to="/admin/moderation"
            class="p-4 bg-surface border border-line rounded-2xl hover:border-primary-600 transition shadow-card flex items-start gap-3.5 group"
          >
            <div class="w-10 h-10 rounded-xl bg-blue-50 text-blue-700 flex items-center justify-center shrink-0 border border-blue-200 group-hover:scale-105 transition">
              <ShieldAlert class="w-5 h-5" />
            </div>
            <div>
              <span class="text-xs font-bold text-content-primary block">Moderasi Kajian</span>
              <span class="text-[11px] text-content-secondary block mt-0.5">Pengawasan konten dakwah publik & pencegahan hoax</span>
            </div>
          </RouterLink>

          <RouterLink
            to="/admin/mosques"
            class="p-4 bg-surface border border-line rounded-2xl hover:border-primary-600 transition shadow-card flex items-start gap-3.5 group"
          >
            <div class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-700 flex items-center justify-center shrink-0 border border-emerald-200 group-hover:scale-105 transition">
              <Building2 class="w-5 h-5" />
            </div>
            <div>
              <span class="text-xs font-bold text-content-primary block">Direktori Masjid</span>
              <span class="text-[11px] text-content-secondary block mt-0.5">Basis data masjid terdaftar se-Indonesia</span>
            </div>
          </RouterLink>

          <RouterLink
            to="/admin/webhooks"
            class="p-4 bg-surface border border-line rounded-2xl hover:border-primary-600 transition shadow-card flex items-start gap-3.5 group"
          >
            <div class="w-10 h-10 rounded-xl bg-purple-50 text-purple-700 flex items-center justify-center shrink-0 border border-purple-200 group-hover:scale-105 transition">
              <Webhook class="w-5 h-5" />
            </div>
            <div>
              <span class="text-xs font-bold text-content-primary block">Monitoring Webhook</span>
              <span class="text-[11px] text-content-secondary block mt-0.5">Log teknis pembayaran Xendit & replay</span>
            </div>
          </RouterLink>
        </div>
      </div>

      <!-- 2 Kolom Bawah: Antrean KYC Terbaru & Moderasi Kajian Terkini -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
        <!-- Kolom Kiri (6 Cols): Tabel Antrean KYC Terbaru -->
        <div class="lg:col-span-6 bg-surface border border-line rounded-2xl overflow-hidden shadow-card flex flex-col justify-between">
          <div>
            <div class="p-4 border-b border-line flex items-center justify-between bg-slate-50">
              <div class="flex items-center gap-2">
                <ShieldCheck class="w-4 h-4 text-amber-700" />
                <h3 class="text-xs font-bold uppercase tracking-wider text-content-primary">
                  Antrean KYC Menunggu Tinjauan
                </h3>
              </div>
              <RouterLink to="/admin/kyc" class="text-xs font-semibold text-primary-700 hover:underline">
                Buka Semua ({{ kycQueue.length }}) &rarr;
              </RouterLink>
            </div>

            <div class="overflow-x-auto">
              <table class="w-full text-left text-xs border-collapse">
                <thead class="bg-slate-50 border-b border-line text-content-secondary">
                  <tr>
                    <th class="py-2.5 px-4 font-semibold">Nama Masjid</th>
                    <th class="py-2.5 px-4 font-semibold">No. DMI</th>
                    <th class="py-2.5 px-4 font-semibold text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-line text-content-primary">
                  <tr v-if="isLoading">
                    <td colspan="3" class="py-6 text-center text-content-muted">Memuat antrean...</td>
                  </tr>
                  <tr v-else-if="kycQueue.length === 0">
                    <td colspan="3" class="py-8 text-center text-content-secondary">
                      Tidak ada antrean KYC yang tertunda saat ini.
                    </td>
                  </tr>
                  <tr
                    v-for="item in kycQueue.slice(0, 5)"
                    :key="item.id"
                    class="hover:bg-slate-50 transition"
                  >
                    <td class="py-3 px-4 font-bold text-content-primary">
                      {{ item.mosque?.name || 'Masjid Pemohon' }}
                    </td>
                    <td class="py-3 px-4 font-mono text-[11px] text-content-secondary">
                      {{ item.dmi_number || '-' }}
                    </td>
                    <td class="py-3 px-4 text-right">
                      <RouterLink
                        :to="`/admin/kyc?review=${item.id}`"
                        class="px-3 py-1 bg-primary-700 hover:bg-primary-800 text-white font-bold text-[11px] rounded-lg transition inline-flex items-center gap-1"
                      >
                        <span>Tinjau</span>
                        <ArrowRight class="w-3 h-3" />
                      </RouterLink>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div class="p-3 border-t border-line bg-slate-50 text-right">
            <RouterLink to="/admin/kyc" class="text-xs font-bold text-primary-700 hover:underline">
              Kelola Seluruh Verifikasi KYC Takmir &rarr;
            </RouterLink>
          </div>
        </div>

        <!-- Kolom Kanan (6 Cols): Kajian Terbaru untuk Moderasi -->
        <div class="lg:col-span-6 bg-surface border border-line rounded-2xl overflow-hidden shadow-card flex flex-col justify-between">
          <div>
            <div class="p-4 border-b border-line flex items-center justify-between bg-slate-50">
              <div class="flex items-center gap-2">
                <ShieldAlert class="w-4 h-4 text-blue-700" />
                <h3 class="text-xs font-bold uppercase tracking-wider text-content-primary">
                  Kajian Dakwah & Moderasi
                </h3>
              </div>
              <RouterLink to="/admin/moderation" class="text-xs font-semibold text-primary-700 hover:underline">
                Buka Moderasi ({{ moderationEvents.length }}) &rarr;
              </RouterLink>
            </div>

            <div class="overflow-x-auto">
              <table class="w-full text-left text-xs border-collapse">
                <thead class="bg-slate-50 border-b border-line text-content-secondary">
                  <tr>
                    <th class="py-2.5 px-4 font-semibold">Judul & Ustadz</th>
                    <th class="py-2.5 px-4 font-semibold">Status</th>
                    <th class="py-2.5 px-4 font-semibold text-right">Tindakan</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-line text-content-primary">
                  <tr v-if="isLoading">
                    <td colspan="3" class="py-6 text-center text-content-muted">Memuat data kajian...</td>
                  </tr>
                  <tr v-else-if="moderationEvents.length === 0">
                    <td colspan="3" class="py-8 text-center text-content-secondary">
                      Belum ada jadwal kajian publik terdaftar.
                    </td>
                  </tr>
                  <tr
                    v-for="ev in moderationEvents.slice(0, 5)"
                    :key="ev.id"
                    class="hover:bg-slate-50 transition"
                  >
                    <td class="py-3 px-4">
                      <p class="font-bold text-content-primary truncate max-w-xs">{{ ev.title }}</p>
                      <p class="text-[11px] text-content-secondary">Ustadz: {{ ev.speaker }}</p>
                    </td>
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
                    <td class="py-3 px-4 text-right">
                      <RouterLink
                        to="/admin/moderation"
                        class="px-2.5 py-1 bg-slate-100 hover:bg-slate-200 text-content-primary font-bold text-[11px] rounded-lg transition inline-flex items-center gap-1"
                      >
                        <span>Periksa</span>
                        <ArrowRight class="w-3 h-3" />
                      </RouterLink>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div class="p-3 border-t border-line bg-slate-50 text-right">
            <RouterLink to="/admin/moderation" class="text-xs font-bold text-primary-700 hover:underline">
              Buka Panel Moderasi Lengkap &rarr;
            </RouterLink>
          </div>
        </div>
      </div>
    </div>
  </AdminLayout>
</template>
