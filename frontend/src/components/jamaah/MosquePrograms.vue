<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import type { IconName } from '@/components/ui/icons'
import JumatBerkahListCard from './jumat/JumatBerkahListCard.vue'
import KajianListCard from './kajian/KajianListCard.vue'
import DonationCard from './DonationCard.vue'
import type { Donation, JumatBerkah, Kajian } from '@/types/jamaah'

type TabValue = 'kajian' | 'jumat' | 'donasi'

const props = defineProps<{
  activeTab: TabValue
  kajianList: Kajian[]
  jumatList: JumatBerkah[]
  donationList: Donation[]
}>()

const emit = defineEmits<{
  'update:activeTab': [value: TabValue]
}>()

const tabs: { value: TabValue; label: string; icon: IconName }[] = [
  { value: 'kajian', label: 'Kajian', icon: 'bookOpen' },
  { value: 'jumat', label: 'Jumat Berkah', icon: 'heart' },
  { value: 'donasi', label: 'Donasi', icon: 'wallet' },
]

function countFor(tab: TabValue) {
  if (tab === 'kajian') return props.kajianList.length
  if (tab === 'jumat') return props.jumatList.length

  return props.donationList.length
}
</script>

<template>
  <section class="space-y-5">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <h2 class="text-lg font-bold text-text sm:text-xl">Program masjid</h2>

      <div class="flex gap-1 rounded-lg bg-surface-muted p-1 sm:w-auto">
        <button
          v-for="tab in tabs"
          :key="tab.value"
          type="button"
          class="flex flex-1 items-center justify-center gap-2 rounded-md px-3 py-2.5 text-sm font-semibold transition sm:flex-none sm:px-4"
          :class="
            activeTab === tab.value
              ? 'bg-surface text-primary shadow-sm'
              : 'text-text-secondary hover:text-text'
          "
          :aria-pressed="activeTab === tab.value"
          @click="emit('update:activeTab', tab.value)"
        >
          <AppIcon :name="tab.icon" :size="16" class="hidden sm:block" />
          {{ tab.label }}
          <span
            class="rounded-full px-1.5 py-0.5 text-[10px] font-bold"
            :class="
              activeTab === tab.value
                ? 'bg-primary-soft text-primary'
                : 'bg-surface text-text-muted'
            "
          >
            {{ countFor(tab.value) }}
          </span>
        </button>
      </div>
    </div>

    <template v-if="activeTab === 'kajian'">
      <div v-if="kajianList.length" class="grid gap-4 sm:grid-cols-2">
        <KajianListCard v-for="kajian in kajianList" :key="kajian.id" :kajian="kajian" />
      </div>

      <EmptyState
        v-else
        icon="bookOpen"
        title="Belum ada kajian terjadwal"
        description="Masjid ini belum memiliki jadwal kajian yang dipublikasikan. Jelajahi kajian dari masjid lain sementara waktu."
        action-label="Lihat tiket kajian"
        action-to="/tiket?jenis=kajian"
      />
    </template>

    <template v-else-if="activeTab === 'jumat'">
      <div v-if="jumatList.length" class="grid gap-4 sm:grid-cols-2">
        <JumatBerkahListCard v-for="item in jumatList" :key="item.id" :item="item" />
      </div>

      <EmptyState
        v-else
        icon="heart"
        title="Belum ada Jumat Berkah"
        description="Masjid ini belum menjadwalkan kegiatan Jumat Berkah. Lihat kegiatan dari masjid lain sementara waktu."
        action-label="Lihat Jumat Berkah"
        action-to="/tiket?jenis=jumat-berkah"
      />
    </template>

    <template v-else>
      <div v-if="donationList.length" class="grid gap-4 sm:grid-cols-2">
        <DonationCard v-for="donation in donationList" :key="donation.id" :donation="donation" />
      </div>

      <EmptyState
        v-else
        icon="wallet"
        title="Belum ada program donasi"
        description="Program donasi masjid ini belum tersedia. Silakan periksa kembali nanti."
      />
    </template>
  </section>
</template>
