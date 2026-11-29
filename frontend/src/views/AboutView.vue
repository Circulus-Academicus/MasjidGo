<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppLayout from '@/components/layout/AppLayout.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import type { IconName } from '@/components/ui/icons'
import { authMosqueImage } from '@/mocks/mosques'

const features: { icon: IconName; title: string; description: string }[] = [
  {
    icon: 'compass',
    title: 'Cari masjid sekitar',
    description:
      'Temukan masjid terdekat lengkap dengan lokasi, jarak tempuh, serta informasi fasilitas jamaah.',
  },
  {
    icon: 'bookOpen',
    title: 'Pantau jadwal kajian',
    description:
      'Lihat jadwal kajian rutin maupun tematik dari berbagai masjid dan daftar langsung dengan praktis.',
  },
  {
    icon: 'ticket',
    title: 'Simpan tiket kegiatan',
    description:
      'Kelola tiket pendaftaran kajian atau acara masjid di satu tempat agar mudah ditunjukkan saat hadir.',
  },
  {
    icon: 'wallet',
    title: 'Donasi program masjid',
    description:
      'Salurkan dukungan untuk berbagai program masjid secara langsung, terarah, dan transparan.',
  },
]

const steps = [
  {
    number: '01',
    title: 'Pilih masjid atau jadwal kajian',
    description:
      'Telusuri masjid di sekitarmu atau buka daftar kajian sesuai topik dan waktu yang kamu inginkan.',
  },
  {
    number: '02',
    title: 'Daftar kegiatan dengan mudah',
    description:
      'Lengkapi pendaftaran kegiatan masjid melalui alur singkat tanpa langkah yang berbelit.',
  },
  {
    number: '03',
    title: 'Simpan dan gunakan tiketmu',
    description:
      'Cek tiket digitalmu kapan saja di menu Tiket Saya saat hari kegiatan berlangsung.',
  },
]
</script>

<template>
  <AppLayout>
    <div class="space-y-12 sm:space-y-16">
      <!-- Hero -->
      <section
        class="relative flex min-h-[190px] items-center overflow-hidden rounded-xl border border-border bg-primary-dark bg-cover bg-center px-5 py-6 sm:min-h-[220px] sm:px-8 lg:min-h-[280px] lg:px-10"
        :style="{ backgroundImage: `url(${authMosqueImage})` }"
      >
        <div
          aria-hidden="true"
          class="absolute inset-0 bg-gradient-to-r from-emerald-950/95 via-emerald-900/75 to-emerald-800/35"
        ></div>

        <div class="relative z-10 max-w-2xl">

          <h1 class="mt-2 text-2xl font-bold leading-tight text-white sm:text-3xl lg:text-4xl">
            Menghubungkan jamaah dengan masjid dan kegiatannya.
          </h1>

          <p class="mt-2 max-w-xl text-sm leading-relaxed text-white/90 sm:text-base">
            MasjidGo adalah portal jamaah untuk menemukan masjid terdekat, mengikuti kajian,
            mengelola tiket kegiatan, dan mendukung program masjid dalam satu alur yang sederhana.
          </p>
        </div>
      </section>

      <!-- Fitur utama -->
      <section class="grid gap-8 lg:grid-cols-[0.85fr_1.15fr] lg:items-start">
        <div class="border-l-4 border-primary-dark pl-4">
          <p class="text-xs font-bold tracking-[0.14em] text-secondary uppercase">
            Peran MasjidGo
          </p>
          <h2 class="mt-1.5 text-xl font-extrabold text-primary-dark sm:text-2xl">
            Kebutuhan jamaah dalam satu alur
          </h2>
          <p class="mt-2 text-sm leading-relaxed text-text-secondary">
            Kami menyatukan informasi masjid, agenda kajian, tiket kegiatan, dan donasi agar lebih
            mudah diakses setiap hari.
          </p>
        </div>

        <div class="grid gap-6 sm:grid-cols-2">
          <div
            v-for="feature in features"
            :key="feature.title"
            class="border-t border-primary-dark/25 pt-4"
          >
            <div class="flex items-center gap-3">
              <span
                class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-primary-dark text-white"
              >
                <AppIcon :name="feature.icon" :size="17" />
              </span>
              <h3 class="text-sm font-bold text-primary-dark">{{ feature.title }}</h3>
            </div>

            <p class="mt-2.5 text-sm leading-relaxed text-text-secondary">
              {{ feature.description }}
            </p>
          </div>
        </div>
      </section>

      <!-- Alur penggunaan -->
      <section class="border-y border-primary-dark/20 py-10">
        <div class="flex flex-col justify-between gap-2 sm:flex-row sm:items-end">
          <div>
            <p class="text-xs font-bold tracking-[0.14em] text-primary-dark uppercase">
              Cara kerja
            </p>
            <h2 class="mt-1 text-xl font-extrabold text-primary-dark sm:text-2xl">
              Mulai gunakan dalam 3 langkah
            </h2>
          </div>
          <p class="text-xs font-semibold text-secondary">Terstruktur dan mudah diikuti</p>
        </div>

        <div class="mt-7 grid gap-8 sm:grid-cols-3">
          <div v-for="step in steps" :key="step.number">
            <span
              class="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-primary-dark text-xs font-extrabold text-white"
            >
              {{ step.number }}
            </span>
            <h3 class="mt-3.5 text-base font-bold text-primary-dark">{{ step.title }}</h3>
            <p class="mt-1.5 text-sm leading-relaxed text-text-secondary">
              {{ step.description }}
            </p>
          </div>
        </div>
      </section>

      <!-- Ajakan akhir -->
      <section
        class="flex flex-col items-start justify-between gap-5 rounded-2xl bg-primary-dark px-6 py-8 text-white sm:flex-row sm:items-center sm:px-10"
      >
        <div class="max-w-xl">
          <p class="text-xs font-bold tracking-[0.14em] text-secondary uppercase">
            Mulai bersama MasjidGo
          </p>
          <h2 class="mt-1 text-xl font-extrabold">
            Temukan masjid dan kegiatan yang sesuai untukmu.
          </h2>
          <p class="mt-1.5 text-sm text-white/80">
            Jelajahi daftar masjid terdekat atau buat akun untuk menyimpan tiket kegiatanmu dengan
            lebih rapi.
          </p>
        </div>

        <div class="flex shrink-0 flex-wrap gap-2.5">
          <RouterLink to="/jelajahi" class="btn btn-white btn-md font-bold text-primary-dark">
            Jelajahi masjid
            <AppIcon name="arrowRight" :size="16" />
          </RouterLink>
          <RouterLink
            to="/daftar"
            class="btn btn-md border border-white/30 text-white hover:bg-white/10"
          >
            Daftar akun
          </RouterLink>
        </div>
      </section>
    </div>
  </AppLayout>
</template>