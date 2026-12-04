<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import {
  AlertCircle,
  Check,
  CheckCircle2,
  Copy,
  LockKeyhole,
  MessageSquareWarning,
  RotateCcw,
  X,
} from '@lucide/vue'
import ModalDialog from './ModalDialog.vue'
import SideDrawer from './SideDrawer.vue'
import UiButton from './UiButton.vue'
import UiBadge from './UiBadge.vue'
import UiField from './UiField.vue'
import UiInput from './UiInput.vue'
import AuditTrail from './AuditTrail.vue'
import {
  ui,
  closeDialog,
  complete,
  decideKyc,
  freezeMosque,
  moderateLecture,
  notify,
  replayWebhook,
  restoreMosque,
} from '../store'

const d = computed(() => ui.dialog?.type)
const dd = computed(() => ui.dialog?.data)
const dr = computed(() => (ui.drawer?.type ? ui.drawer : null))
const copied = ref(false)
const busy = ref(false)

// toast hilang otomatis
let timer: ReturnType<typeof setTimeout>
watch(
  () => ui.toastSeq,
  () => {
    clearTimeout(timer)
    if (ui.toast) timer = setTimeout(() => (ui.toast = ''), 4000)
  },
)

const payload = computed(() =>
  JSON.stringify(
    dr.value?.data?.payload ?? {
      id: dr.value?.data?.id ?? '',
      provider: dr.value?.data?.provider,
      event: dr.value?.data?.event,
      status: dr.value?.data?.status,
    },
    null,
    2,
  ),
)
const copyPayload = () => {
  navigator.clipboard?.writeText(payload.value).catch(() => {})
  copied.value = true
  setTimeout(() => (copied.value = false), 2000)
}
const closeDrawer = () => (ui.drawer = null)
const act = computed(() => String(dd.value?.action ?? ''))
const VERB: Record<string, string> = {
  Tandai: 'menandai',
  Hapus: 'menghapus',
  Pulihkan: 'memulihkan',
}
const verb = computed(() => VERB[act.value] ?? act.value.toLowerCase())

const reject = async () => {
  if (!dd.value?.id || busy.value) return
  busy.value = true
  const res = await decideKyc(dd.value.id, 'rejected', ui.reason.trim())
  busy.value = false
  if (!res.ok) {
    notify(res.message || 'Gagal menolak pengajuan KYC.', 'Gagal')
    return
  }
  complete('Pengajuan ditolak dan alasan tercatat.')
}
const approve = async () => {
  if (!dd.value?.id || busy.value) return
  busy.value = true
  const res = await decideKyc(dd.value.id, 'approved')
  busy.value = false
  if (!res.ok) {
    notify(res.message || 'Gagal menyetujui KYC.', 'Gagal')
    return
  }
  complete('KYC disetujui dan tercatat di audit log.')
}
const replay = async () => {
  if (!dd.value?.id || busy.value) return
  busy.value = true
  const res = await replayWebhook(dd.value.id)
  busy.value = false
  if (!res.ok) {
    notify(res.message || 'Gagal mengirim ulang webhook.', 'Gagal')
    return
  }
  ui.drawer = null
  complete('Webhook berhasil dikirim ulang.')
}
const moderate = async () => {
  if (!dd.value?.id || busy.value) return
  busy.value = true
  const res = await moderateLecture(
    dd.value.id,
    act.value as 'Tandai' | 'Hapus' | 'Pulihkan',
    ui.reason.trim(),
  )
  busy.value = false
  if (!res.ok) {
    notify(res.message || 'Gagal memproses moderasi.', 'Gagal')
    return
  }
  complete(`Kajian berhasil ${act.value.toLowerCase()}.`)
}
const freeze = async () => {
  if (!dd.value?.id || busy.value) return
  busy.value = true
  const res = await freezeMosque(dd.value.id)
  busy.value = false
  if (!res.ok) {
    notify(res.message || 'Gagal membekukan masjid.', 'Gagal')
    return
  }
  complete('Masjid berhasil dibekukan.')
}
const unfreeze = async () => {
  if (!dd.value?.id || busy.value) return
  busy.value = true
  const res = await restoreMosque(dd.value.id)
  busy.value = false
  if (!res.ok) {
    notify(res.message || 'Gagal memulihkan masjid.', 'Gagal')
    return
  }
  complete('Masjid berhasil dipulihkan.')
}
</script>

<template>
  <!-- Drawer Webhook -->
  <SideDrawer
    :open="dr?.type === 'webhook'"
    title="Detail Webhook"
    :subtitle="dr?.data?.id"
    @close="closeDrawer"
  >
    <template v-if="dr?.type === 'webhook'">
      <div class="drawer-meta">
        <div>
          <span>Status</span
          ><UiBadge :tone="dr.data.status === 'Gagal' ? 'red' : 'green'">{{
            dr.data.status
          }}</UiBadge>
        </div>
        <div>
          <span>Penyedia</span><strong>{{ dr.data.provider }}</strong>
        </div>
        <div>
          <span>Waktu</span><strong>{{ dr.data.time }}</strong>
        </div>
        <div>
          <span>Event</span><code>{{ dr.data.event }}</code>
        </div>
      </div>
      <div class="json-head">
        <span>Payload JSON · hanya-baca</span>
        <button @click="copyPayload">
          <Copy :size="14" /> {{ copied ? 'Tersalin' : 'Salin' }}
        </button>
      </div>
      <pre class="json-view"><code>{{ payload }}</code></pre>
      <AuditTrail text="Webhook diterima dan gagal diproses otomatis" />
    </template>
    <template #footer>
      <UiButton variant="secondary" @click="closeDrawer">Tutup</UiButton>
      <UiButton
        :disabled="dr?.data?.status !== 'Gagal'"
        @click="ui.dialog = { type: 'replay', data: dr?.data }"
        ><template #icon><RotateCcw :size="16" /></template>Jalankan Replay Idempoten</UiButton
      >
    </template>
  </SideDrawer>

  <!-- Tolak KYC -->
  <ModalDialog
    :open="d === 'reject-kyc'"
    title="Tolak Pengajuan"
    description="Takmir akan menerima hasil evaluasi melalui notifikasi in-app dan email."
    danger
    @close="closeDialog"
  >
    <UiField label="Alasan penolakan (wajib)">
      <template #icon><MessageSquareWarning :size="13" /></template>
      <textarea
        v-model="ui.reason"
        class="input textarea"
        placeholder="Jelaskan data yang perlu diperbaiki..."
      />
    </UiField>
    <div class="impact-note">
      <AlertCircle :size="16" /> Takmir akan menerima alasan ini dan bisa mengajukan ulang.
    </div>
    <template #footer>
      <UiButton variant="secondary" @click="closeDialog">Batal</UiButton>
      <UiButton variant="danger" :disabled="!ui.reason.trim()" @click="reject"
        >Tolak Pengajuan</UiButton
      >
    </template>
  </ModalDialog>

  <!-- Setujui KYC -->
  <ModalDialog
    :open="d === 'approve-kyc'"
    title="Setujui Pengajuan KYC?"
    :description="`${dd?.name ?? 'Masjid ini'} akan mendapatkan status Terverifikasi dan akses penuh secara gratis.`"
    @close="closeDialog"
  >
    <template #footer>
      <UiButton variant="secondary" @click="closeDialog">Batal</UiButton>
      <UiButton @click="approve"
        ><template #icon><Check :size="16" /></template>Ya, Setujui</UiButton
      >
    </template>
  </ModalDialog>

  <!-- Replay webhook -->
  <ModalDialog
    :open="d === 'replay'"
    title="Jalankan Replay Idempoten?"
    description="Webhook gagal akan diproses ulang dengan kunci idempotensi yang sama."
    danger
    @close="closeDialog"
  >
    <div class="impact-note">
      <AlertCircle :size="16" /> Sistem akan mencegah pencatatan donasi ganda.
    </div>
    <template #footer>
      <UiButton variant="secondary" @click="closeDialog">Batal</UiButton>
      <UiButton variant="danger" @click="replay"
        ><template #icon><RotateCcw :size="16" /></template>Jalankan Replay Idempoten</UiButton
      >
    </template>
  </ModalDialog>

  <!-- Moderasi -->
  <ModalDialog
    :open="d === 'moderation'"
    :title="`${act} Kajian?`"
    :description="`Anda akan ${verb} kajian “${dd?.title ?? ''}”.`"
    :danger="act === 'Hapus'"
    @close="closeDialog"
  >
    <UiField label="Alasan singkat (wajib)">
      <template #icon><MessageSquareWarning :size="13" /></template>
      <textarea
        v-model="ui.reason"
        class="input textarea"
        placeholder="Tuliskan alasan tindakan ini..."
      />
    </UiField>
    <template #footer>
      <UiButton variant="secondary" @click="closeDialog">Batal</UiButton>
      <UiButton
        :variant="act === 'Hapus' ? 'danger' : 'primary'"
        :disabled="!ui.reason.trim()"
        @click="moderate"
        >{{ act }}</UiButton
      >
    </template>
  </ModalDialog>

  <!-- Bekukan masjid -->
  <ModalDialog
    :open="d === 'freeze'"
    title="Bekukan Akun Masjid (Suspend)"
    description="Masjid yang dibekukan tidak akan muncul di aplikasi Jamaah dan donasi QRIS dinonaktifkan sementara."
    danger
    @close="closeDialog"
  >
    <div class="impact-note">
      <AlertCircle :size="16" /> Tindakan ini berdampak langsung pada jamaah dan pengurus.
    </div>
    <UiField label="Ketik nama masjid untuk mengonfirmasi pembekuan">
      <template #icon><LockKeyhole :size="13" /></template>
      <UiInput v-model="ui.confirmName" placeholder="Ketik nama masjid persis" />
    </UiField>
    <template #footer>
      <UiButton variant="secondary" @click="closeDialog">Batal</UiButton>
      <UiButton variant="danger" :disabled="ui.confirmName !== dd?.name" @click="freeze"
        >Konfirmasi Pembekuan</UiButton
      >
    </template>
  </ModalDialog>

  <!-- Pulihkan masjid -->
  <ModalDialog
    :open="d === 'unfreeze'"
    title="Pulihkan Akun Masjid?"
    :description="`${dd?.name ?? 'Masjid ini'} akan kembali muncul di aplikasi Jamaah dan donasi QRIS diaktifkan lagi.`"
    @close="closeDialog"
  >
    <template #footer>
      <UiButton variant="secondary" @click="closeDialog">Batal</UiButton>
      <UiButton @click="unfreeze"
        ><template #icon><RotateCcw :size="16" /></template>Ya, Pulihkan</UiButton
      >
    </template>
  </ModalDialog>

  <!-- Toast -->
  <div v-if="ui.toast" class="toast" role="status" aria-live="polite">
    <CheckCircle2 :size="20" />
    <div>
      <strong>{{ ui.toastTitle }}</strong
      ><span>{{ ui.toast }}</span>
    </div>
    <button aria-label="Tutup notifikasi" @click="ui.toast = ''"><X :size="16" /></button>
  </div>
</template>
