<script setup lang="ts">
import { reactive, ref } from 'vue'

import {
  approveSwap,
  assignSlot,
  dutyRoles,
  notify,
  rejectSwap,
  roster,
  staffNames,
  swaps,
  type DutyRole,
  type SwapRequest,
} from '../tkStore'
import TkBtn from './TkBtn.vue'
import TkCard from './TkCard.vue'
import TkField from './TkField.vue'
import TkIcon from './TkIcon.vue'
import TkModal from './TkModal.vue'
import TkPageTitle from './TkPageTitle.vue'
import TkPill from './TkPill.vue'

const fillOpen = ref(false)
const form = reactive({ date: roster[0]?.date ?? '', role: 'Imam' as DutyRole, name: '' })
const error = ref('')
const rejecting = ref<SwapRequest | null>(null)

function openFill(date?: string, role?: DutyRole) {
  error.value = ''
  Object.assign(form, { date: date ?? roster[0]?.date ?? '', role: role ?? 'Imam', name: '' })
  fillOpen.value = true
}
function saveFill() {
  if (!form.name.trim()) {
    error.value = 'Nama petugas wajib diisi.'
    return
  }
  if (assignSlot(form.date, form.role, form.name)) {
    fillOpen.value = false
    notify(
      `${form.name.trim()} dijadwalkan sebagai ${form.role} (${form.date}). Pengingat H-1 menunggu dikirim.`,
    )
  }
}
function approve(s: SwapRequest) {
  if (approveSwap(s.id))
    notify(`Tukar jadwal disetujui: ${s.who} dan petugas lain bertukar slot ${s.role}.`)
}
function confirmReject() {
  if (!rejecting.value) return
  rejectSwap(rejecting.value.id)
  notify(`Permintaan tukar jadwal ${rejecting.value.who} ditolak.`)
  rejecting.value = null
}
</script>

<template>
  <TkPageTitle
    title="Petugas Sholat"
    subtitle="Roster mingguan dan pengingat petugas via WhatsApp."
  >
    <TkBtn icon="plus" @click="openFill()">Isi jadwal</TkBtn>
  </TkPageTitle>
  <div class="roster">
    <TkCard v-for="d in roster" :key="d.date">
      <div class="roster-date">
        <TkIcon name="calendar" /><b>{{ d.date }}</b
        ><TkPill tone="green" icon="send">Pengingat H-1</TkPill>
      </div>
      <div v-for="s in d.slots" :key="s.role" :class="['roster-slot', { empty: !s.name }]">
        <span>{{ s.role }}</span>
        <b>{{ s.name ?? 'Slot kosong' }}</b>
        <button v-if="!s.name" @click="openFill(d.date, s.role)">Isi slot</button>
        <TkPill
          v-else
          :tone="s.remind === 'Terkirim' ? 'green' : 'orange'"
          :icon="s.remind === 'Terkirim' ? 'check' : 'clock'"
          >{{ s.remind }}</TkPill
        >
      </div>
    </TkCard>
  </div>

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
      <TkField label="Hari"
        ><select v-model="form.date">
          <option v-for="d in roster" :key="d.date">{{ d.date }}</option>
        </select></TkField
      >
      <TkField label="Peran"
        ><select v-model="form.role">
          <option v-for="r in dutyRoles" :key="r">{{ r }}</option>
        </select></TkField
      >
      <TkField label="Nama petugas" :error="error"
        ><input v-model="form.name" list="staff-names" placeholder="Pilih atau ketik nama"
      /></TkField>
      <datalist id="staff-names"><option v-for="n in staffNames" :key="n" :value="n" /></datalist>
    </div>
    <template #footer>
      <TkBtn variant="outline" @click="fillOpen = false">Batal</TkBtn>
      <TkBtn icon="check" @click="saveFill">Simpan jadwal</TkBtn>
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
