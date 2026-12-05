<script setup lang="ts">
import { computed } from 'vue'

import AppIcon from '@/components/ui/AppIcon.vue'
import type { IconName } from '@/components/ui/icons'
import { getInitials } from '@/utils/format'

const props = defineProps<{
  name: string
  email: string
  phone: string
  city?: string
  joinedAt: string
  avatarUrl?: string
}>()

const emit = defineEmits<{
  changePhoto: []
  removePhoto: []
}>()

const initials = computed(() => getInitials(props.name))

const biodata = computed<{ label: string; value: string; icon: IconName }[]>(() => [
  { label: 'Email', value: props.email || '-', icon: 'mail' },
  { label: 'Nomor telepon', value: props.phone || '-', icon: 'phone' },
  { label: 'Bergabung sejak', value: props.joinedAt || '-', icon: 'calendar' },
])
</script>

<template>
  <section class="card overflow-hidden">
    <!-- Header Profil -->
    <div class="flex items-center gap-4 border-b border-primary-muted/70 bg-primary-soft/50 p-5">
      <button
        type="button"
        class="group relative shrink-0 cursor-pointer rounded-2xl focus:outline-none focus-visible:ring-2 focus-visible:ring-primary"
        aria-label="Ubah foto profil"
        title="Ubah foto profil"
        @click="emit('changePhoto')"
      >
        <span
          class="flex h-16 w-16 items-center justify-center overflow-hidden rounded-2xl bg-primary-dark text-lg font-extrabold text-white transition group-hover:opacity-90"
        >
          <img
            v-if="avatarUrl"
            :src="avatarUrl"
            :alt="`Foto profil ${name}`"
            class="h-full w-full object-cover"
          />
          <template v-else>{{ initials }}</template>
        </span>

        <!-- Overlay ikon kamera saat hover -->
        <span
          class="absolute inset-0 flex items-center justify-center rounded-2xl bg-black/40 text-white opacity-0 transition group-hover:opacity-100"
        >
          <AppIcon name="image" :size="18" />
        </span>
      </button>

      <div class="min-w-0 flex-1">
        <h2 class="truncate text-lg font-bold text-text">{{ name }}</h2>

        <div class="mt-1.5 flex flex-wrap items-center gap-x-2.5 gap-y-1">
          <span class="badge badge-primary text-primary-dark">Jamaah terdaftar</span>

          <button
            type="button"
            class="text-[11px] font-semibold text-primary-dark transition hover:text-primary hover:underline"
            @click="emit('changePhoto')"
          >
            {{ avatarUrl ? 'Ganti foto' : 'Tambah foto' }}
          </button>

          <button
            v-if="avatarUrl"
            type="button"
            class="text-[11px] font-semibold text-danger transition hover:underline"
            @click="emit('removePhoto')"
          >
            Hapus
          </button>
        </div>
      </div>
    </div>

    <!-- Daftar Biodata -->
    <dl class="space-y-3.5 p-5 text-sm">
      <div v-for="item in biodata" :key="item.label" class="flex items-start gap-3">
        <span
          class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-primary-soft text-primary-dark"
        >
          <AppIcon :name="item.icon" :size="14" />
        </span>
        <div class="min-w-0 flex-1">
          <dt class="text-[11px] text-text-muted">{{ item.label }}</dt>
          <dd class="truncate font-medium text-text">{{ item.value }}</dd>
        </div>
      </div>
    </dl>
  </section>
</template>