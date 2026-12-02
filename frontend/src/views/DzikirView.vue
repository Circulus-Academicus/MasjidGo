<script setup lang="ts">
import { computed, ref } from 'vue'

import AppLayout from '@/components/layout/AppLayout.vue'
import DzikirCard from '@/components/jamaah/dzikir/DzikirCard.vue'
import TasbihCounter from '@/components/jamaah/dzikir/TasbihCounter.vue'
import PageBanner from '@/components/ui/PageBanner.vue'
import SegmentedTabs from '@/components/ui/SegmentedTabs.vue'
import { useToast } from '@/composables/useToast'
import { dzikirGroups, dzikirItems } from '@/constants/dzikir'
import { useTasbihStore } from '@/stores/tasbih'
import type { DzikirGroupId, DzikirItem } from '@/types/dzikir'

type DzikirTab = 'tasbih' | 'dzikir'

const tabs = [
  { value: 'tasbih', label: 'Tasbih digital', icon: 'sparkles' as const },
  { value: 'dzikir', label: 'Dzikir harian', icon: 'bookOpen' as const },
]

const { show } = useToast()
const tasbih = useTasbihStore()

const activeTab = ref<DzikirTab>('tasbih')
const activeGroup = ref<DzikirGroupId>('setelah-salat')

const groupInfo = computed(() => dzikirGroups.find((group) => group.id === activeGroup.value))
const visibleItems = computed(() => dzikirItems.filter((item) => item.group === activeGroup.value))

function selectTab(value: string) {
  activeTab.value = value === 'dzikir' ? 'dzikir' : 'tasbih'
}

function countWithTasbih(item: DzikirItem) {
  if (!item.counterId) return

  tasbih.selectPreset(item.counterId, item.count)
  activeTab.value = 'tasbih'
  window.scrollTo({ top: 0, behavior: 'smooth' })
  show(`Tasbih diatur: ${item.title}, ${item.count} kali.`, 'info')
}
</script>

<template>
  <AppLayout>
    <div class="space-y-6">
      <PageBanner
        title="Dzikir &amp; tasbih"
        description="Hitung dzikirmu dengan tasbih digital atau baca dzikir harian lengkap dengan artinya."
      >
        <SegmentedTabs
          tone="onDark"
          :model-value="activeTab"
          :options="tabs"
          aria-label="Pilih fitur"
          @update:model-value="selectTab"
        />
      </PageBanner>

      <TasbihCounter v-if="activeTab === 'tasbih'" />

      <section v-else class="space-y-5">
        <div class="flex flex-wrap items-center gap-2" role="group" aria-label="Kelompok dzikir">
          <button
            v-for="group in dzikirGroups"
            :key="group.id"
            type="button"
            class="chip"
            :class="activeGroup === group.id && 'chip-active'"
            :aria-pressed="activeGroup === group.id"
            @click="activeGroup = group.id"
          >
            {{ group.label }}
          </button>
        </div>

        <p v-if="groupInfo" class="text-sm text-text-muted">{{ groupInfo.description }}</p>

        <div class="grid gap-4 lg:grid-cols-2">
          <DzikirCard
            v-for="item in visibleItems"
            :key="item.id"
            :item="item"
            @count="countWithTasbih"
          />
        </div>
      </section>

      <p class="text-center text-[11px] leading-relaxed text-text-muted">
        Bacaan disusun dari rujukan umum. Konsultasikan dengan ustaz untuk tata cara dan keutamaan
        yang lengkap.
      </p>
    </div>
  </AppLayout>
</template>
