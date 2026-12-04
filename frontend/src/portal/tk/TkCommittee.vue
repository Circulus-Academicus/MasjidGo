<script setup lang="ts">
import { reactive, ref } from 'vue'

import {
  inviteMember,
  members,
  notify,
  phoneTaken,
  removeMember,
  updateMemberRole,
  type Member,
  type MemberRole,
} from '../tkStore'
import { isValidPhone } from './format'
import TkBtn from './TkBtn.vue'
import TkCard from './TkCard.vue'
import TkEmpty from './TkEmpty.vue'
import TkField from './TkField.vue'
import TkModal from './TkModal.vue'
import TkPageTitle from './TkPageTitle.vue'
import TkPill from './TkPill.vue'

const open = ref(false)
const saving = ref(false)
const form = reactive({ phone: '', role: 'Panitia' as 'Bendahara' | 'Panitia' })
const errors = reactive<Record<string, string>>({})
const removing = ref<Member | null>(null)

function openInvite() {
  Object.keys(errors).forEach((k) => delete errors[k])
  Object.assign(form, { phone: '', role: 'Panitia' })
  open.value = true
}
async function sendInvite() {
  Object.keys(errors).forEach((k) => delete errors[k])
  if (!isValidPhone(form.phone)) errors.phone = 'Nomor HP tidak valid. Contoh: 0812 3456 7890.'
  else if (phoneTaken(form.phone)) errors.phone = 'Nomor ini sudah terdaftar di panitia.'
  if (Object.keys(errors).length || saving.value) return
  saving.value = true
  const res = await inviteMember({ phone: form.phone, role: form.role })
  saving.value = false
  if (!res.ok) {
    errors.phone = res.message || 'Gagal mengundang anggota.'
    return
  }
  open.value = false
  notify(`Anggota dengan nomor ${form.phone.trim()} ditambahkan sebagai ${form.role}.`)
}
async function onRoleChange(m: Member, role: Exclude<MemberRole, 'Owner'>) {
  const res = await updateMemberRole(m.userId, role)
  if (!res.ok) {
    notify(res.message || 'Gagal mengubah peran.')
    return
  }
  notify(`Peran ${m.name} diubah menjadi ${role}.`)
}
async function confirmRemove() {
  if (!removing.value) return
  const target = removing.value
  const res = await removeMember(target.userId)
  removing.value = null
  if (!res.ok) {
    notify(res.message || 'Gagal mengeluarkan anggota.')
    return
  }
  notify(`${target.name} dikeluarkan dari panitia.`)
}
</script>

<template>
  <TkPageTitle title="Panitia" subtitle="Kelola akses pengurus dan panitia masjid.">
    <TkBtn icon="plus" @click="openInvite">Undang anggota</TkBtn>
  </TkPageTitle>
  <TkCard class="table-card">
    <div class="table-title">
      <div>
        <h2>Anggota</h2>
        <p>
          {{ members.filter((m) => m.status === 'Aktif').length }} aktif,
          {{ members.filter((m) => m.status === 'Diundang').length }} menunggu konfirmasi
        </p>
      </div>
    </div>
    <div v-for="m in members" :key="m.id" class="member-row">
      <div class="avatar">{{ m.name.slice(0, 2).toUpperCase() }}</div>
      <div>
        <b>{{ m.name }}</b
        ><span>{{ m.phone }}</span>
      </div>
      <TkPill :tone="m.role === 'Owner' ? 'gold' : 'green'">{{ m.role }}</TkPill>
      <TkPill
        :tone="m.status === 'Aktif' ? 'green' : 'orange'"
        :icon="m.status === 'Aktif' ? 'check' : 'clock'"
        >{{ m.status }}</TkPill
      >
      <select
        v-if="m.role !== 'Owner' && m.status === 'Aktif'"
        :value="m.role"
        class="role-select"
        :aria-label="`Peran ${m.name}`"
        @change="onRoleChange(m, ($event.target as HTMLSelectElement).value as 'Bendahara' | 'Panitia')"
      >
        <option>Bendahara</option>
        <option>Panitia</option>
      </select>
      <button v-if="m.role !== 'Owner'" class="text-button danger" @click="removing = m">
        {{ m.status === 'Diundang' ? 'Batalkan undangan' : 'Keluarkan' }}
      </button>
      <span v-else class="muted-note">Pemilik tidak dapat dikeluarkan</span>
    </div>
    <TkEmpty v-if="!members.length" mode="empty" @reset="openInvite" />
  </TkCard>

  <TkModal
    :open="open"
    title="Undang anggota"
    description="Tambahkan pengurus menggunakan nomor HP akun MasjidGo miliknya."
    icon="user"
    @close="open = false"
  >
    <div class="form-grid single">
      <TkField label="Nomor HP" :error="errors.phone"
        ><input v-model="form.phone" inputmode="tel" placeholder="08xx xxxx xxxx"
      /></TkField>
      <TkField label="Peran"
        ><select v-model="form.role">
          <option>Panitia</option>
          <option>Bendahara</option>
        </select></TkField
      >
    </div>
    <template #footer>
      <TkBtn variant="outline" @click="open = false">Batal</TkBtn>
      <TkBtn icon="send" :disabled="saving" @click="sendInvite">Tambahkan anggota</TkBtn>
    </template>
  </TkModal>

  <TkModal
    :open="!!removing"
    :title="removing?.status === 'Diundang' ? 'Batalkan undangan?' : 'Keluarkan anggota?'"
    danger
    @close="removing = null"
  >
    <p class="modal-note">
      <b>{{ removing?.name }}</b>
      {{
        removing?.status === 'Diundang'
          ? 'tidak akan bisa bergabung lewat undangan ini.'
          : 'kehilangan akses ke masjid ini.'
      }}
    </p>
    <template #footer>
      <TkBtn variant="outline" @click="removing = null">Batal</TkBtn>
      <TkBtn variant="danger" @click="confirmRemove">Ya, lanjutkan</TkBtn>
    </template>
  </TkModal>
</template>
