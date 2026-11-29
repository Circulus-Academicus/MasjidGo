<script setup lang="ts">
import { RouterLink, useRoute } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import { isNavItemActive, mainNav } from '@/constants/navigation'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const auth = useAuthStore()
</script>

<template>
  <nav class="ml-4 hidden items-center gap-0.5 lg:flex" aria-label="Navigasi utama">
    <RouterLink
      v-for="item in mainNav"
      :key="item.to"
      v-slot="{ href, navigate }"
      :to="item.to"
      custom
    >
      <a
        :href="href"
        :aria-current="isNavItemActive(item, route.path) ? 'page' : undefined"
        class="relative rounded-md px-3 py-2 text-sm font-medium whitespace-nowrap transition-colors"
        :class="
          isNavItemActive(item, route.path)
            ? 'font-semibold text-primary-dark'
            : 'text-text-secondary hover:bg-surface-muted hover:text-text'
        "
        @click="navigate"
      >
        {{ item.label }}

        <template v-if="item.requiresAuth && !auth.isLoggedIn">
          <AppIcon name="lock" :size="12" class="ml-1 inline text-text-muted" aria-hidden="true" />
          <span class="sr-only">(perlu masuk)</span>
        </template>

        <span
          v-if="isNavItemActive(item, route.path)"
          aria-hidden="true"
          class="absolute inset-x-3 -bottom-[13px] h-0.5 rounded-full bg-primary-dark"
        />
      </a>
    </RouterLink>
  </nav>
</template>
