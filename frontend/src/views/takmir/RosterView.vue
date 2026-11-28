<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import {
  Users2,
  Clock,
  UserPlus,
  Trash2,
  ArrowRightLeft,
  Check,
  X,
  Plus,
  Shield,
  Calendar,
} from 'lucide-vue-next'
import TakmirLayout from '@/layouts/TakmirLayout.vue'
import { dutyService } from '@/services/dutyService'
import { mosqueService } from '@/services/mosqueService'
import { useAuthStore } from '@/stores/auth'
import { formatDateIndo } from '@/utils/format'
import { ApiClientError } from '@/services/api'
import type {
  DutyRoster,
  MosqueMember,
  MemberRole,
  DutyType,
  PrayerType,
} from '@/types'

const authStore = useAuthStore()

const duties = ref<DutyRoster[]>([])
const members = ref<MosqueMember[]>([])
const isLoading = ref(true)

// Add Committee Form
const isAddMemberModalOpen = ref(false)
const newMemberPhone = ref('+62')
const newMemberRole = ref<MemberRole>('committee')
const isSubmittingMember = ref(false)

// Set Duty Roster Form
const isSetDutyModalOpen = ref(false)
const dutyUserId = ref('')
const dutyRole = ref<DutyType>('imam')
const dutyPrayer = ref<PrayerType>('subuh')
const dutyDate = ref(new Date().toISOString().split('T')[0])
const isSubmittingDuty = ref(false)

const activeMosqueId = computed(() => authStore.activeMosqueId)

async function loadData() {
  if (!activeMosqueId.value) {
    isLoading.value = false
    return
  }
  try {
    isLoading.value = true
    const [rosters, memList] = await Promise.all([
      dutyService.listDutyRosters(activeMosqueId.value).catch(() => []),
      mosqueService.listMembers(activeMosqueId.value).catch(() => []),
    ])
    const safeMemList = Array.isArray(memList) ? memList : []
    duties.value = Array.isArray(rosters) ? rosters : []
    members.value = safeMemList
    if (safeMemList.length > 0 && safeMemList[0] && !dutyUserId.value) {
      dutyUserId.value = safeMemList[0].user_id
    }
  } catch (err) {
    console.warn(err)
  } finally {
    isLoading.value = false
  }
}

async function handleAddMember() {
  if (!activeMosqueId.value || !newMemberPhone.value.startsWith('+62')) {
    alert('Nomor HP wajib diawali dengan format +62.')
    return
  }
  try {
    isSubmittingMember.value = true
    await mosqueService.inviteMember(
      activeMosqueId.value,
      newMemberPhone.value.trim(),
      newMemberRole.value
    )
    isAddMemberModalOpen.value = false
    newMemberPhone.value = '+62'
    alert('Pengurus/panitia berhasil ditambahkan!')
    await loadData()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      alert(err.message)
    } else {
      alert('Gagal menambahkan panitia.')
    }
  } finally {
    isSubmittingMember.value = false
  }
}

async function handleRemoveMember(userId: string) {
  if (!activeMosqueId.value) return
  if (!confirm('Apakah Anda yakin ingin menghapus anggota panitia ini?')) return
  try {
    await mosqueService.removeMember(activeMosqueId.value, userId)
    await loadData()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      alert(err.message)
    } else {
      alert('Gagal menghapus panitia.')
    }
  }
}

async function handleSetDuty() {
  if (!activeMosqueId.value || !dutyUserId.value || !dutyDate.value) {
    alert('Harap lengkapi formulir jadwal tugas.')
    return
  }
  try {
    isSubmittingDuty.value = true
    await dutyService.setDutyRosters(activeMosqueId.value, [
      {
        user_id: dutyUserId.value,
        duty: dutyRole.value,
        prayer: dutyPrayer.value,
        duty_date: dutyDate.value,
      },
    ])
    isSetDutyModalOpen.value = false
    alert('Jadwal tugas imam/muazin berhasil diperbarui!')
    await loadData()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      alert(err.message)
    } else {
      alert('Gagal mengatur jadwal tugas.')
    }
  } finally {
    isSubmittingDuty.value = false
  }
}

onMounted(() => {
  loadData()
})

watch(
  () => authStore.activeMosqueId,
  () => {
    loadData()
  }
)
</script>

<template>
  <TakmirLayout>
    <div class="space-y-6">
      <!-- Title Header -->
      <div class="pb-4 border-b border-line flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <h2 class="text-xl font-black text-content-primary">
            Roster Petugas Sholat & Manajemen Panitia
          </h2>
          <p class="text-xs text-content-secondary mt-0.5">
            Atur jadwal imam, khatib, muazin, serta tambahkan rekan pengurus DKM tanpa batasan kuota.
          </p>
        </div>
      </div>

      <!-- 2-Column Desktop 1440x900 Layout -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
        <!-- Left Column: Duty Rosters (7 Cols) -->
        <div class="lg:col-span-7 space-y-4">
          <div class="bg-surface border border-line rounded-2xl p-5 shadow-card">
            <div class="flex items-center justify-between pb-3 mb-4 border-b border-line">
              <div class="flex items-center gap-2">
                <Clock class="w-4 h-4 text-primary-700" />
                <h3 class="text-xs font-bold uppercase tracking-wider text-content-primary">
                  Jadwal Tugas Imam / Khatib / Muazin
                </h3>
              </div>

              <button
                type="button"
                @click="isSetDutyModalOpen = true"
                class="px-3 py-1.5 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl shadow-sm transition flex items-center gap-1"
              >
                <Plus class="w-3.5 h-3.5" />
                <span>Atur Jadwal Tugas</span>
              </button>
            </div>

            <!-- Duty Schedule Table -->
            <div v-if="isLoading" class="py-10 text-center text-xs text-content-muted">
              Memuat jadwal tugas...
            </div>

            <div v-else-if="duties.length === 0" class="py-10 text-center text-xs text-content-secondary">
              Belum ada jadwal tugas yang tersusun. Klik "Atur Jadwal Tugas" untuk menugaskan imam atau muazin.
            </div>

            <div v-else class="space-y-2">
              <div
                v-for="d in duties"
                :key="d.id"
                class="p-3 bg-slate-50 border border-line rounded-xl flex items-center justify-between text-xs hover:bg-white transition"
              >
                <div>
                  <div class="flex items-center gap-2">
                    <span class="font-bold uppercase text-primary-800">{{ d.prayer }}</span>
                    <span class="px-2 py-0.5 rounded bg-slate-200 text-content-secondary font-semibold text-[10px] uppercase">
                      {{ d.duty }}
                    </span>
                  </div>
                  <p class="text-[11px] text-content-muted mt-0.5 tabular-nums">
                    Tanggal: {{ formatDateIndo(d.duty_date) }}
                  </p>
                </div>

                <div class="text-right">
                  <span class="font-bold text-content-primary block">{{ d.user?.name || 'Petugas DKM' }}</span>
                  <span
                    :class="[
                      'text-[10px] font-semibold',
                      d.status === 'confirmed' ? 'text-semantic-success' : 'text-secondary-600',
                    ]"
                  >
                    Status: {{ d.status }}
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Right Column: Committee Management (5 Cols) -->
        <div class="lg:col-span-5 space-y-4">
          <div class="bg-surface border border-line rounded-2xl p-5 shadow-card">
            <div class="flex items-center justify-between pb-3 mb-4 border-b border-line">
              <div class="flex items-center gap-2">
                <Users2 class="w-4 h-4 text-primary-700" />
                <h3 class="text-xs font-bold uppercase tracking-wider text-content-primary">
                  Pengurus & Panitia Masjid
                </h3>
              </div>

              <button
                type="button"
                @click="isAddMemberModalOpen = true"
                class="px-3 py-1.5 bg-slate-900 hover:bg-slate-800 text-white font-bold text-xs rounded-xl shadow-sm transition flex items-center gap-1"
              >
                <UserPlus class="w-3.5 h-3.5" />
                <span>+ Panitia</span>
              </button>
            </div>

            <p class="text-[11px] text-content-secondary mb-3">
              Tambahkan panitia sebanyak yang dibutuhkan tanpa batasan kuota.
            </p>

            <!-- Members List -->
            <div v-if="isLoading" class="py-6 text-center text-xs text-content-muted">
              Memuat data pengurus...
            </div>

            <div v-else class="space-y-2">
              <div
                v-for="m in members"
                :key="m.id"
                class="p-3 bg-slate-50 border border-line rounded-xl flex items-center justify-between text-xs"
              >
                <div class="flex-1 pr-2 min-w-0">
                  <p class="font-bold text-content-primary truncate">{{ m.user?.name || 'Nama Panitia' }}</p>
                  <p class="text-[11px] text-content-secondary tabular-nums">{{ m.user?.phone }}</p>
                  <span class="inline-block mt-1 text-[10px] font-bold uppercase px-2 py-0.5 rounded bg-slate-200 text-content-secondary">
                    {{ m.member_role }}
                  </span>
                </div>

                <button
                  v-if="m.member_role !== 'owner'"
                  type="button"
                  @click="handleRemoveMember(m.user_id)"
                  class="p-2 text-content-muted hover:text-semantic-danger rounded-lg transition"
                  title="Hapus Panitia"
                >
                  <Trash2 class="w-4 h-4" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Modal: Tambah Panitia via Nomor HP -->
    <div
      v-if="isAddMemberModalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60"
      role="dialog"
      aria-modal="true"
    >
      <div class="bg-surface rounded-2xl border border-line max-w-sm w-full p-6 shadow-2xl">
        <div class="flex items-center justify-between pb-3 border-b border-line mb-4">
          <h3 class="text-sm font-bold text-content-primary">Tambah Panitia via Nomor HP</h3>
          <button
            type="button"
            @click="isAddMemberModalOpen = false"
            class="p-1 rounded text-content-secondary hover:text-content-primary"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <form @submit.prevent="handleAddMember" class="space-y-3.5">
          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">
              Nomor Ponsel Akun (+62)
            </label>
            <input
              v-model="newMemberPhone"
              type="tel"
              placeholder="+628123456789"
              required
              class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page tabular-nums font-mono"
            />
            <p class="text-[10px] text-content-muted mt-1">
              Pengurus harus sudah mendaftarkan akun di MasjidGo dengan nomor ini.
            </p>
          </div>

          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">
              Peran Hak Akses
            </label>
            <select
              v-model="newMemberRole"
              class="w-full p-2 text-xs border border-line rounded-lg bg-page focus:border-primary-600 focus:outline-none"
            >
              <option value="committee">Committee (Panitia / Scanner)</option>
              <option value="treasurer">Treasurer (Bendahara Kas)</option>
              <option value="owner">Owner (Ketua Takmir)</option>
            </select>
          </div>

          <div class="pt-3 flex justify-end gap-2">
            <button
              type="button"
              @click="isAddMemberModalOpen = false"
              class="px-4 py-2 border border-line rounded-xl text-xs font-semibold text-content-secondary hover:bg-slate-50"
            >
              Batal
            </button>
            <button
              type="submit"
              :disabled="isSubmittingMember"
              class="px-5 py-2 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl shadow transition disabled:opacity-50"
            >
              {{ isSubmittingMember ? 'Menambahkan...' : 'Simpan Panitia' }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Modal: Atur Jadwal Tugas Sholat -->
    <div
      v-if="isSetDutyModalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60"
      role="dialog"
      aria-modal="true"
    >
      <div class="bg-surface rounded-2xl border border-line max-w-sm w-full p-6 shadow-2xl">
        <div class="flex items-center justify-between pb-3 border-b border-line mb-4">
          <h3 class="text-sm font-bold text-content-primary">Atur Jadwal Tugas Ibadah</h3>
          <button
            type="button"
            @click="isSetDutyModalOpen = false"
            class="p-1 rounded text-content-secondary hover:text-content-primary"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <form @submit.prevent="handleSetDuty" class="space-y-3.5">
          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">Pilih Petugas DKM</label>
            <select
              v-model="dutyUserId"
              class="w-full p-2 text-xs border border-line rounded-lg bg-page focus:border-primary-600 focus:outline-none"
            >
              <option v-for="m in members" :key="m.user_id" :value="m.user_id">
                {{ m.user?.name || m.user?.phone }}
              </option>
            </select>
          </div>

          <div class="grid grid-cols-2 gap-2">
            <div>
              <label class="block text-xs font-semibold text-content-secondary mb-1">Tugas</label>
              <select
                v-model="dutyRole"
                class="w-full p-2 text-xs border border-line rounded-lg bg-page focus:border-primary-600 focus:outline-none"
              >
                <option value="imam">Imam</option>
                <option value="khotib">Khatib</option>
                <option value="muazin">Muazin</option>
              </select>
            </div>

            <div>
              <label class="block text-xs font-semibold text-content-secondary mb-1">Waktu Sholat</label>
              <select
                v-model="dutyPrayer"
                class="w-full p-2 text-xs border border-line rounded-lg bg-page focus:border-primary-600 focus:outline-none"
              >
                <option value="subuh">Subuh</option>
                <option value="dzuhur">Dzuhur</option>
                <option value="ashar">Ashar</option>
                <option value="maghrib">Maghrib</option>
                <option value="isya">Isya</option>
                <option value="jumat">Jumat</option>
              </select>
            </div>
          </div>

          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">Tanggal Bertugas</label>
            <input
              v-model="dutyDate"
              type="date"
              required
              class="w-full p-2 text-xs border border-line rounded-lg bg-page tabular-nums"
            />
          </div>

          <div class="pt-3 flex justify-end gap-2">
            <button
              type="button"
              @click="isSetDutyModalOpen = false"
              class="px-4 py-2 border border-line rounded-xl text-xs font-semibold text-content-secondary hover:bg-slate-50"
            >
              Batal
            </button>
            <button
              type="submit"
              :disabled="isSubmittingDuty"
              class="px-5 py-2 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl shadow transition disabled:opacity-50"
            >
              {{ isSubmittingDuty ? 'Menyimpan...' : 'Tetapkan Tugas' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </TakmirLayout>
</template>
