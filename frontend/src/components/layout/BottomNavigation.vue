<script setup lang="ts">
import { RouterLink, useRoute } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import { isNavItemActive, mainNav } from '@/constants/navigation'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const auth = useAuthStore()
</script>

<template>
  <nav
    class="fixed inset-x-0 bottom-0 z-40 border-t border-white/15 bg-primary-dark shadow-lg lg:hidden"
    aria-label="Navigasi bawah"
  >
    <div
      class="mx-auto grid max-w-xl grid-cols-5 gap-0.5 px-1.5 pt-1.5 pb-[max(0.5rem,env(safe-area-inset-bottom))]"
    >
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
          class="group flex min-w-0 flex-col items-center gap-1 rounded-lg px-0.5 py-1 transition active:scale-95"
          @click="navigate"
        >
          <span
            class="relative flex h-7 w-9 items-center justify-center rounded-md transition-colors"
            :class="
              isNavItemActive(item, route.path)
                ? 'bg-white text-primary-dark shadow-xs'
                : 'text-white/75 group-hover:bg-white/15 group-hover:text-white'
            "
          >
            <AppIcon
              :name="item.icon"
              :size="19"
              :stroke-width="isNavItemActive(item, route.path) ? 2.1 : 1.75"
            />

            <template v-if="item.requiresAuth && !auth.isLoggedIn">
              <AppIcon
                name="lock"
                :size="10"
                class="absolute -top-0.5 -right-0.5 rounded-full bg-primary-dark text-white/90 transition-colors group-hover:text-white"
                aria-hidden="true"
              />
              <span class="sr-only">(perlu masuk)</span>
            </template>
          </span>

          <span
            class="w-full truncate text-center text-[10px] leading-none transition-colors"
            :class="
              isNavItemActive(item, route.path)
                ? 'font-bold text-white'
                : 'font-medium text-white/75 group-hover:text-white'
            "
          >
            {{ item.shortLabel ?? item.label }}
          </span>
        </a>
      </RouterLink>
    </div>
  </nav>
</template>