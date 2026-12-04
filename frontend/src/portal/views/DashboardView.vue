<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'

import { usePortalIdentity } from '../identity'
import { ArrowRight, Bot, ClipboardCheck, Mosque, User, Webhook } from '@lucide/vue'
import PageTitle from '../components/PageTitle.vue'
import UiCard from '../components/UiCard.vue'
import UiBadge from '../components/UiBadge.vue'
import SectionHead from '../components/SectionHead.vue'
import DataTable from '../components/DataTable.vue'
import { admin, failedWebhookCount, pendingKycCount } from '../store'

const router = useRouter()
const me = usePortalIdentity()
const stats = computed(() => [
  {
    label: 'Antrean KYC Menunggu',
    value: String(admin.stats?.verifications_pending ?? pendingKycCount.value),
    icon: ClipboardCheck,
    to: '/admin/kyc',
    tone: 'orange',
    badge: 'Perlu tindakan',
  },
  {
    label: 'Total Masjid Terverifikasi',
    value: String(
      admin.stats?.mosques?.verified ??
        admin.mosques.filter((m) => m.status === 'Terverifikasi').length,
    ),
    icon: Mosque,
    to: '/admin/masjid',
    tone: 'green',
    badge: 'Aktif Gratis',
  },
  {
    label: 'Webhook Pembayaran Gagal',
    value: String(failedWebhookCount.value),
    icon: Webhook,
    to: '/admin/webhook',
    tone: 'red',
    badge: 'Perlu tindakan',
  },
])
const dashKyc = computed(() => admin.kyc.filter((r) => r.status === 'Menunggu').slice(0, 4))
const columns = [
  { key: 'name', label: 'Nama Masjid' },
  { key: 'city', label: 'Kota' },
  { key: 'date', label: 'Tanggal Ajuan' },
  { key: 'status', label: 'Status' },
  { key: 'action', label: 'Aksi' },
]
</script>
<template>
  <PageTitle
    :title="`Assalamu’alaikum, ${me.firstName.value}`"
    description="Berikut ringkasan kondisi platform hari ini."
  />
  <div class="stat-grid">
    <UiCard v-for="s in stats" :key="s.label" :class="['stat-card', { danger: s.tone === 'red' }]">
      <div class="stat-top">
        <div class="stat-icon"><component :is="s.icon" :size="20" /></div>
        <UiBadge :tone="s.tone">{{ s.badge }}</UiBadge>
      </div>
      <div class="stat-value">{{ s.value }}</div>
      <p>{{ s.label }}</p>
      <button @click="router.push(s.to)">Lihat daftar <ArrowRight :size="14" /></button>
    </UiCard>
  </div>
  <div class="dashboard-grid">
    <UiCard>
      <SectionHead title="Antrean KYC Terbaru" subtitle="Pengajuan yang menunggu peninjauan">
        <template #action
          ><button class="text-link" @click="router.push('/admin/kyc')">
            Lihat semua <ArrowRight :size="14" /></button
        ></template>
      </SectionHead>
      <DataTable :columns="columns" :rows="dashKyc">
        <template #cell-name="{ row }"
          ><strong>{{ row.name }}</strong></template
        >
        <template #cell-status><UiBadge tone="orange">Menunggu</UiBadge></template>
        <template #cell-action="{ row }"
          ><button class="row-action" @click="router.push('/admin/kyc/' + row.id)">
            Tinjau <ArrowRight :size="13" /></button
        ></template>
      </DataTable>
    </UiCard>
    <UiCard class="activity-card">
      <SectionHead title="Aktivitas Terakhir" subtitle="Jejak perubahan terbaru" />
      <div v-if="admin.activities.length" class="timeline">
        <div v-for="(a, i) in admin.activities" :key="i" class="timeline-item">
          <div class="timeline-dot">
            <Bot v-if="a[0] === 'Sistem'" :size="14" /><User v-else :size="14" />
          </div>
          <div>
            <p>
              <strong>{{ a[0] }}</strong> {{ a[1] }}
            </p>
            <span>{{ a[2] }}</span>
          </div>
        </div>
      </div>
      <p v-else style="color: var(--muted); font-size: 13px; padding: 12px 0;">
        Belum ada aktivitas pada sesi ini.
      </p>
    </UiCard>
  </div>
</template>
