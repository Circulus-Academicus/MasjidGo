<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppLayout from '@/components/layout/AppLayout.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import DonationSection from '@/components/jamaah/DonationSection.vue'
import GuestFeaturePrompt from '@/components/jamaah/GuestFeaturePrompt.vue'
import HomeHero from '@/components/jamaah/HomeHero.vue'
import KajianSection from '@/components/jamaah/KajianSection.vue'
import NearbyMosques from '@/components/jamaah/NearbyMosques.vue'
import PrayerCard from '@/components/jamaah/PrayerCard.vue'
import type { IconName } from '@/components/ui/icons'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()

const quickLinks: {
  to: string
  label: string
  description: string
  icon: IconName
  /** Fitur yang baru bisa dipakai setelah masuk. */
  requiresAuth?: boolean
}[] = [
  {
    to: '/jelajahi',
    label: 'Jelajahi masjid',
    description: 'Temukan masjid & fasilitas terdekat',
    icon: 'compass',
  },
  {
    to: '/tiket?jenis=kajian',
    label: 'Jadwal kajian',
    description: 'Ikuti kajian pekan ini',
    icon: 'bookOpen',
    requiresAuth: true,
  },
  {
    to: '/tiket?jenis=jumat-berkah',
    label: 'Jumat Berkah',
    description: 'Ambil kupon makan siang Jumat',
    icon: 'heart',
    requiresAuth: true,
  },
  {
    to: '/dzikir',
    label: 'Dzikir & tasbih',
    description: 'Hitung dzikir dan baca dzikir harian',
    icon: 'sparkles',
  },
]
</script>

<template>
  <AppLayout>
    <div class="space-y-8 sm:space-y-10">
      <HomeHero />

      <section class="grid gap-5 lg:grid-cols-3">
        <PrayerCard class="lg:col-span-2" />

        <div class="card p-5">
          <h2 class="text-sm font-bold text-text">Akses cepat</h2>

          <ul class="mt-2 divide-y divide-border">
            <li v-for="link in quickLinks" :key="link.to">
              <RouterLink :to="link.to" class="group flex items-center gap-3 py-3 transition">
                <span
                  class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-primary-soft text-primary"
                >
                  <AppIcon :name="link.icon" :size="17" />
                </span>

                <span class="min-w-0 flex-1">
                  <span class="block text-sm font-semibold text-text">{{ link.label }}</span>
                  <span class="block truncate text-xs text-text-muted">
                    {{ link.description }}
                  </span>
                </span>

                <template v-if="link.requiresAuth && !auth.isLoggedIn">
                  <AppIcon name="lock" :size="15" class="text-text-muted" aria-hidden="true" />
                  <span class="sr-only">Perlu masuk</span>
                </template>

                <AppIcon
                  v-else
                  name="chevronRight"
                  :size="16"
                  class="text-text-muted transition group-hover:translate-x-0.5 group-hover:text-primary"
                />
              </RouterLink>
            </li>
          </ul>
        </div>
      </section>

      <NearbyMosques />

      <!-- Kajian, Jumat Berkah, dan donasi hanya untuk yang sudah masuk. -->
      <template v-if="auth.isLoggedIn">
        <KajianSection />

        <DonationSection />
      </template>

      <GuestFeaturePrompt v-else />
    </div>
  </AppLayout>
</template>
