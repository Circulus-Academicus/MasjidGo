<script setup lang="ts">
import AppLayout from '@/components/layout/AppLayout.vue'
import DonationSection from '@/components/jamaah/DonationSection.vue'
import GuestFeaturePrompt from '@/components/jamaah/GuestFeaturePrompt.vue'
import HomeHero from '@/components/jamaah/HomeHero.vue'
import KajianSection from '@/components/jamaah/KajianSection.vue'
import NearbyMosques from '@/components/jamaah/NearbyMosques.vue'
import PrayerCard from '@/components/jamaah/PrayerCard.vue'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
</script>

<template>
  <AppLayout>
    <div class="space-y-8 sm:space-y-10">
      <HomeHero />

      <section>
        <PrayerCard />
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