<script setup lang="ts">
import AppFooter from './AppFooter.vue'
import AppHeader from './AppHeader.vue'
import BottomNavigation from './BottomNavigation.vue'
</script>

<template>
  <div class="flex min-h-screen flex-col bg-background">
    <a
      href="#konten-utama"
      class="sr-only rounded-lg bg-surface px-4 py-2 text-sm font-semibold text-primary shadow-pop focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-[120]"
    >
      Lewati ke konten utama
    </a>

    <AppHeader />

    <main
      id="konten-utama"
      class="mx-auto w-full max-w-[1200px] flex-1 px-4 pt-6 pb-28 sm:px-6 sm:pt-8 lg:px-8 lg:pb-12"
    >
      <slot />
    </main>

    <AppFooter />

    <BottomNavigation />
  </div>
</template>
