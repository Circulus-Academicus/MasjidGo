<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import { takmirDashboardUrl } from '@/constants/links'
import { useMosqueApplicationStore } from '@/stores/mosqueApplication'
import type { MosqueApplicationStatus } from '@/types/mosqueApplication'
import { formatSubmittedDate } from '@/utils/date'

const store = useMosqueApplicationStore()

const application = computed(() => store.application)

const statusClass: Record<MosqueApplicationStatus, string> = {
  'Menunggu Verifikasi': 'badge-secondary',
  Disetujui: 'badge-primary',
  Ditolak: 'badge-danger',
}

const statusNote: Record<MosqueApplicationStatus, string> = {
  'Menunggu Verifikasi': 'Tim MasjidGo sedang memeriksa data dan bukti kepengurusanmu.',
  Disetujui: 'Masjidmu sudah terverifikasi. Kelola kegiatannya lewat dashboard takmir.',
  Ditolak: 'Pengajuan belum dapat disetujui. Perbaiki datanya lalu ajukan kembali.',
}

// Pembatalan butuh dua kali ketuk agar tidak terjadi karena salah sentuh.
const isConfirmingCancel = ref(false)
let cancelTimer: ReturnType<typeof setTimeout> | undefined

function requestCancel() {
  if (!isConfirmingCancel.value) {
    isConfirmingCancel.value = true
    cancelTimer = setTimeout(() => {
      isConfirmingCancel.value = false
    }, 3000)

    return
  }

  clearTimeout(cancelTimer)
  isConfirmingCancel.value = false
  store.cancel()
}

onBeforeUnmount(() => clearTimeout(cancelTimer))
</script>

<template>
  <!-- Sudah mengajukan: tampilkan status -->
  <section v-if="application" class="card card-pad border-primary-muted">
    <div class="flex items-start justify-between gap-3">
      <div class="flex min-w-0 items-start gap-3">
        <span
          class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-primary-soft text-primary-dark"
        >
          <AppIcon name="mosque" :size="19" />
        </span>

        <div class="min-w-0">
          <p class="text-[11px] font-bold tracking-[0.14em] text-primary-dark uppercase">
            Pengajuan masjid
          </p>
          <h2 class="truncate text-base font-bold text-text">{{ application.mosqueName }}</h2>
          <p class="mt-0.5 text-xs text-text-muted">
            {{ application.city }} · diajukan {{ formatSubmittedDate(application.submittedAt) }}
          </p>
        </div>
      </div>

      <span class="badge shrink-0" :class="statusClass[application.status]">
        {{ application.status }}
      </span>
    </div>

    <p class="mt-3 text-sm leading-relaxed text-text-secondary">
      {{ statusNote[application.status] }}
    </p>

    <p v-if="application.rejectionReason" class="callout callout-warning mt-3 text-xs">
      {{ application.rejectionReason }}
    </p>

    <p class="mt-3 font-mono text-[11px] tracking-wide text-text-muted">
      No. pengajuan {{ application.id }}
    </p>

    <div class="mt-4 flex flex-wrap items-center gap-2">
      <template v-if="application.status !== 'Ditolak'">
        <a
          v-if="takmirDashboardUrl"
          :href="takmirDashboardUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="btn btn-primary btn-md bg-primary-dark hover:bg-primary-hover"
        >
          Buka dashboard takmir
          <AppIcon name="external" :size="15" />
        </a>

        <button
          v-else
          type="button"
          class="btn btn-outline btn-md"
          disabled
          title="Alamat dashboard takmir belum diatur (VITE_TAKMIR_URL)."
        >
          Dashboard takmir belum tersedia
        </button>
      </template>

      <RouterLink
        v-if="store.canApply"
        to="/profil/daftarkan-masjid"
        class="btn btn-primary btn-md bg-primary-dark hover:bg-primary-hover"
      >
        Ajukan kembali
      </RouterLink>

      <button
        v-if="application.status === 'Menunggu Verifikasi'"
        type="button"
        class="btn btn-md"
        :class="isConfirmingCancel ? 'btn-danger' : 'btn-ghost'"
        @click="requestCancel"
      >
        {{ isConfirmingCancel ? 'Ketuk lagi untuk membatalkan' : 'Batalkan pengajuan' }}
      </button>
    </div>
  </section>

  <!-- Belum mengajukan: ajakan -->
  <section
    v-else
    class="card card-pad flex flex-col gap-4 border-primary-muted bg-gradient-to-br from-primary-soft/60 to-surface sm:flex-row sm:items-center sm:justify-between"
  >
    <div class="flex items-start gap-3">
      <span
        class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-primary-dark text-white"
      >
        <AppIcon name="mosque" :size="19" />
      </span>

      <div>
        <h2 class="text-base font-bold text-text">Kamu pengurus masjid?</h2>
        <p class="mt-1 text-sm leading-relaxed text-text-secondary">
          Daftarkan masjidmu agar jadwal kajian, Jumat Berkah, dan donasinya bisa dikelola lewat
          MasjidGo.
        </p>
      </div>
    </div>

    <RouterLink
      to="/profil/daftarkan-masjid"
      class="btn btn-primary btn-md w-fit shrink-0 bg-primary-dark hover:bg-primary-hover"
    >
      Daftarkan masjid sekarang
      <AppIcon name="arrowRight" :size="16" />
    </RouterLink>
  </section>
</template>
