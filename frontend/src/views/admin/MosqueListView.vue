<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import {
  Building2,
  Search,
  AlertOctagon,
  ShieldCheck,
  RotateCcw,
  X,
  AlertTriangle,
} from 'lucide-vue-next'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { mosqueService } from '@/services/mosqueService'
import { adminService } from '@/services/adminService'
import { formatDateIndo } from '@/utils/format'
import { ApiClientError } from '@/services/api'
import type { Mosque } from '@/types'

const route = useRoute()

const mosques = ref<Mosque[]>([])
const isLoading = ref(true)
const searchQuery = ref((route.query.q as string) || '')

// Freeze Mosque Modal with exact typing requirement
const isSuspendModalOpen = ref(false)
const selectedMosqueForSuspend = ref<Mosque | null>(null)
const typedConfirmation = ref('')
const isSuspending = ref(false)

async function loadMosques() {
  try {
    isLoading.value = true
    const list = await mosqueService.listMosques({
      q: searchQuery.value.trim() || undefined,
    })
    mosques.value = Array.isArray(list) ? list : []
  } catch (err) {
    console.warn(err)
  } finally {
    isLoading.value = false
  }
}

function openSuspendModal(m: Mosque) {
  selectedMosqueForSuspend.value = m
  typedConfirmation.value = ''
  isSuspendModalOpen.value = true
}

const isTypingExactMatch = computed(() => {
  if (!selectedMosqueForSuspend.value) return false
  return typedConfirmation.value.trim() === selectedMosqueForSuspend.value.name.trim()
})

async function handleConfirmSuspend() {
  if (!selectedMosqueForSuspend.value || !isTypingExactMatch.value) return

  try {
    isSuspending.value = true
    await adminService.suspendMosque(selectedMosqueForSuspend.value.id)
    alert(`Masjid "${selectedMosqueForSuspend.value.name}" telah berhasil dibekukan (suspended).`)
    isSuspendModalOpen.value = false
    await loadMosques()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      alert(err.message)
    } else {
      alert('Gagal membekukan masjid.')
    }
  } finally {
    isSuspending.value = false
  }
}

async function handleRestoreMosque(mosqueId: string) {
  if (!confirm('Pulihkan status masjid menjadi terverifikasi aktif?')) return
  try {
    await adminService.approveMosque(mosqueId)
    alert('Masjid berhasil dipulihkan!')
    await loadMosques()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) alert(err.message)
  }
}

onMounted(() => {
  loadMosques()
})

watch(
  () => route.query.q,
  (val) => {
    searchQuery.value = (val as string) || ''
    loadMosques()
  }
)
</script>

<template>
  <AdminLayout>
    <div class="space-y-6">
      <div class="flex flex-col md:flex-row md:items-center justify-between gap-4 pb-4 border-b border-line">
        <div>
          <h2 class="text-xl font-black text-content-primary">Direktori Masjid Nasional</h2>
          <p class="text-xs text-content-secondary mt-0.5">
            Daftar seluruh masjid yang terdaftar pada ekosistem MasjidGo di seluruh Indonesia.
          </p>
        </div>

        <!-- Search Form -->
        <form @submit.prevent="loadMosques" class="relative w-full md:w-80">
          <Search class="w-4 h-4 text-content-muted absolute left-3 top-3" />
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Cari nama atau alamat masjid..."
            class="w-full pl-9 pr-4 py-2 text-xs border border-line rounded-xl focus:border-primary-600 focus:outline-none bg-surface"
          />
        </form>
      </div>

      <!-- Mosques Table (Strictly NO Package Column!) -->
      <div class="bg-surface border border-line rounded-2xl overflow-hidden shadow-card">
        <div class="overflow-x-auto">
          <table class="w-full text-left text-xs border-collapse">
            <thead class="bg-slate-50 border-b border-line text-content-secondary">
              <tr>
                <th class="py-3 px-4 font-semibold">Nama Masjid & Tautan</th>
                <th class="py-3 px-4 font-semibold">Alamat Lengkap</th>
                <th class="py-3 px-4 font-semibold">Referensi QRIS</th>
                <th class="py-3 px-4 font-semibold">Status Legalitas</th>
                <th class="py-3 px-4 font-semibold">Terdaftar Sejak</th>
                <th class="py-3 px-4 font-semibold text-right">Tindakan Tata Kelola</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-line text-content-primary">
              <tr v-if="isLoading">
                <td colspan="6" class="py-8 text-center text-content-muted">Memuat direktori masjid...</td>
              </tr>
              <tr v-else-if="mosques.length === 0">
                <td colspan="6" class="py-10 text-center text-content-secondary">
                  Tidak ada data masjid yang sesuai kriteria pencarian.
                </td>
              </tr>
              <tr
                v-for="m in mosques"
                :key="m.id"
                class="hover:bg-slate-50 transition"
              >
                <!-- Name & Slug -->
                <td class="py-3 px-4">
                  <p class="font-bold text-content-primary">{{ m.name }}</p>
                  <p class="text-[11px] text-content-muted font-mono">/m/{{ m.slug }}</p>
                </td>

                <!-- Address -->
                <td class="py-3 px-4 text-content-secondary max-w-xs truncate">
                  {{ m.address }}
                </td>

                <!-- QRIS Ref -->
                <td class="py-3 px-4 font-mono tabular-nums text-content-secondary text-[11px]">
                  {{ m.qris_ref || '-' }}
                </td>

                <!-- Status Badge -->
                <td class="py-3 px-4">
                  <span
                    :class="[
                      'px-2 py-0.5 rounded text-[10px] font-bold uppercase',
                      m.status === 'verified'
                        ? 'bg-emerald-100 text-emerald-800'
                        : m.status === 'suspended'
                        ? 'bg-red-100 text-red-800'
                        : 'bg-amber-100 text-amber-900',
                    ]"
                  >
                    {{ m.status }}
                  </span>
                </td>

                <!-- Date -->
                <td class="py-3 px-4 tabular-nums text-content-secondary whitespace-nowrap">
                  {{ formatDateIndo(m.created_at) }}
                </td>

                <!-- Actions: Bekukan / Pulihkan -->
                <td class="py-3 px-4 text-right whitespace-nowrap">
                  <button
                    v-if="m.status !== 'suspended'"
                    type="button"
                    @click="openSuspendModal(m)"
                    class="px-3 py-1 rounded bg-red-50 hover:bg-red-100 text-semantic-danger border border-red-200 text-[11px] font-bold transition inline-flex items-center gap-1"
                  >
                    <AlertOctagon class="w-3.5 h-3.5" />
                    <span>Bekukan</span>
                  </button>

                  <button
                    v-else
                    type="button"
                    @click="handleRestoreMosque(m.id)"
                    class="px-3 py-1 rounded bg-emerald-50 hover:bg-emerald-100 text-primary-800 border border-emerald-200 text-[11px] font-bold transition inline-flex items-center gap-1"
                  >
                    <RotateCcw class="w-3.5 h-3.5" />
                    <span>Pulihkan</span>
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Modal Konfirmasi Pembekuan (Wajib Ketik Ulang Nama Masjid Persis) -->
    <div
      v-if="isSuspendModalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60"
      role="dialog"
      aria-modal="true"
    >
      <div class="bg-surface rounded-2xl border border-line max-w-md w-full p-6 shadow-2xl space-y-4">
        <div class="flex items-center justify-between pb-3 border-b border-line">
          <div class="flex items-center gap-2 text-semantic-danger">
            <AlertTriangle class="w-5 h-5" />
            <h3 class="text-sm font-bold">Konfirmasi Pembekuan Masjid</h3>
          </div>
          <button
            type="button"
            @click="isSuspendModalOpen = false"
            class="p-1 rounded text-content-secondary hover:text-content-primary"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <div class="p-3 bg-red-50 border border-red-200 rounded-xl text-xs text-red-950 leading-relaxed">
          Tindakan ini akan menonaktifkan seluruh fitur publik, kode QRIS, dan akses scanner lapangan untuk masjid:
          <span class="font-black block mt-1 text-sm select-all">{{ selectedMosqueForSuspend?.name }}</span>
        </div>

        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Untuk melanjutkan, ketik ulang nama masjid di atas secara persis:
          </label>
          <input
            v-model="typedConfirmation"
            type="text"
            :placeholder="selectedMosqueForSuspend?.name"
            class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-red-600 focus:outline-none bg-page"
          />
        </div>

        <div class="pt-2 flex justify-end gap-2">
          <button
            type="button"
            @click="isSuspendModalOpen = false"
            class="px-4 py-2 border border-line rounded-xl text-xs font-semibold text-content-secondary hover:bg-slate-50"
          >
            Batal
          </button>
          <button
            type="button"
            @click="handleConfirmSuspend"
            :disabled="!isTypingExactMatch || isSuspending"
            class="px-5 py-2 bg-semantic-danger hover:bg-red-700 text-white font-bold text-xs rounded-xl shadow transition disabled:opacity-40"
          >
            {{ isSuspending ? 'Membekukan...' : 'Konfirmasi Bekukan Masjid' }}
          </button>
        </div>
      </div>
    </div>
  </AdminLayout>
</template>
