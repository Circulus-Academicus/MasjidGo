<script setup lang="ts">
import { reactive, ref } from 'vue'

import {
  approveSwap,
  assignSlot,
  dutyRoles,
  members,
  notify,
  rejectSwap,
  roster,
  swaps,
  type DutyRole,
  type SwapRequest,
} from '../tkStore'
import { todayISO } from './format'
import TkBtn from './TkBtn.vue'
import TkCard from './TkCard.vue'
import TkEmpty from './TkEmpty.vue'
import TkField from './TkField.vue'
import TkIcon from './TkIcon.vue'
import TkModal from './TkModal.vue'
import TkPageTitle from './TkPageTitle.vue'
import TkPill from './TkPill.vue'

const fillOpen = ref(false)
const saving = ref(false)
const form = reactive({
  dateISO: todayISO(),
  role: 'Imam' as DutyRole,
  userId: '',
})
const error = ref('')
const rejecting = ref<SwapRequest | null>(null)

function openFill(dateISO?: string, role?: DutyRole) {
  error.value = ''
  Object.assign(form, {
    dateISO: dateISO ?? roster[0]?.dateISO ?? todayISO(),
    role: role ?? 'Imam',
    userId: members[0]?.userId ?? '',
  })
  fillOpen.value = true
}
async function saveFill() {
  if (!form.dateISO) {
    error.value = 'Tanggal wajib diisi.'
    return
  }
  if (!form.userId) {
    error.value = 'Pilih petugas dari daftar panitia/pengurus.'
    return
  }
  saving.value = true
  const res = await assignSlot(form.dateISO, form.role, form.userId)
  saving.value = false
  if (!res.ok) {
    error.value = res.message || 'Gagal menyimpan jadwal.'
    return
  }
  const pickedName = members.find((m) => m.userId === form.userId)?.name ?? 'Petugas'
  fillOpen.value = false
  notify(`${pickedName} dijadwalkan sebagai ${form.role}.`)
}
async function approve(s: SwapRequest) {
  const res = await approveSwap(s.id)
  if (!res.ok) {
    notify(res.message || 'Gagal menyetujui tukar jadwal.')
    return
  }
  notify(`Tukar jadwal disetujui: ${s.who}.`)
}
async function confirmReject() {
  if (!rejecting.value) return
  const who = rejecting.value.who
  const res = await rejectSwap(rejecting.value.id)
  rejecting.value = null
  if (!res.ok) {
    notify(res.message || 'Gagal menolak tukar jadwal.')
    return
  }
  notify(`Permintaan tukar jadwal ${who} ditolak.`)
}
</script>

<template>
  <TkPageTitle
    title="Petugas Sholat"
    subtitle="Roster mingguan dan pengingat petugas via WhatsApp."
  >
    <TkBtn icon="plus" @click="openFill()">Isi jadwal</TkBtn>
  </TkPageTitle>
  <div v-if="roster.length" class="roster">
    <TkCard v-for="d in roster" :key="d.dateISO">
      <div class="roster-date">
        <TkIcon name="calendar" /><b>{{ d.date }}</b
        ><TkPill tone="green" icon="send">Pengingat H-1</TkPill>
      </div>
      <div v-for="s in d.slots" :key="s.role" :class="['roster-slot', { empty: !s.name }]">
        <span>{{ s.role }}</span>
        <b>{{ s.name ?? 'Slot kosong' }}</b>
        <button v-if="!s.name" @click="openFill(d.dateISO, s.role)">Isi slot</button>
        <TkPill
          v-else
          :tone="s.remind === 'Terkirim' ? 'green' : 'orange'"
          :icon="s.remind === 'Terkirim' ? 'check' : 'clock'"
          >{{ s.remind }}</TkPill
        >
      </div>
    </TkCard>
  </div>
  <TkEmpty v-else mode="empty" @reset="openFill()" />

  <div class="section-heading">
    <div>
      <h2>Kotak masuk tukar jadwal</h2>
      <p>
        {{
          swaps.length
            ? `${swaps.length} permintaan menunggu keputusan`
            : 'Tidak ada permintaan menunggu'
        }}
      </p>
    </div>
  </div>
  <TkCard v-for="s in swaps" :key="s.id" class="swap-card">
    <div class="avatar">{{ s.who.slice(0, 2).toUpperCase() }}</div>
    <div>
      <b>{{ s.who }}</b>
      <p>Meminta tukar jadwal {{ s.role.toLowerCase() }} {{ s.fromDate }} dengan {{ s.toDate }}.</p>
    </div>
    <div class="button-row">
      <TkBtn variant="danger" @click="rejecting = s">Tolak</TkBtn
      ><TkBtn @click="approve(s)">Setujui</TkBtn>
    </div>
  </TkCard>
  <TkCard v-if="!swaps.length" class="empty-inline"
    >Semua permintaan tukar jadwal sudah diproses.</TkCard
  >

  <TkModal
    :open="fillOpen"
    title="Isi jadwal petugas"
    description="Petugas akan menerima pengingat H-1 sebelum hari tugas."
    icon="calendar"
    @close="fillOpen = false"
  >
    <div class="form-grid single">
      <TkField label="Tanggal"><input v-model="form.dateISO" type="date" /></TkField>
      <TkField label="Peran"
        ><select v-model="form.role">
          <option v-for="r in dutyRoles" :key="r">{{ r }}</option>
        </select></TkField
      >
      <TkField label="Petugas" :error="error"
        ><select v-model="form.userId">
          <option value="" disabled>Pilih pengurus / panitia</option>
          <option v-for="m in members" :key="m.userId" :value="m.userId">
            {{ m.name }} ({{ m.role }})
          </option>
        </select></TkField
      >
    </div>
    <template #footer>
      <TkBtn variant="outline" @click="fillOpen = false">Batal</TkBtn>
      <TkBtn icon="check" :disabled="saving" @click="saveFill">Simpan jadwal</TkBtn>
    </template>
  </TkModal>

  <TkModal :open="!!rejecting" title="Tolak tukar jadwal?" danger @close="rejecting = null">
    <p class="modal-note">
      Permintaan dari <b>{{ rejecting?.who }}</b> ditolak dan jadwal tidak berubah.
    </p>
    <template #footer>
      <TkBtn variant="outline" @click="rejecting = null">Batal</TkBtn>
      <TkBtn variant="danger" @click="confirmReject">Tolak permintaan</TkBtn>
    </template>
  </TkModal>
</template>
