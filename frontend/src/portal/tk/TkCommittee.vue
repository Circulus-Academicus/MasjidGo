<script setup lang="ts">
import { reactive, ref } from 'vue'

import { inviteMember, members, notify, phoneTaken, removeMember, type Member } from '../tkStore'
import { isValidPhone } from './format'
import TkBtn from './TkBtn.vue'
import TkCard from './TkCard.vue'
import TkField from './TkField.vue'
import TkModal from './TkModal.vue'
import TkPageTitle from './TkPageTitle.vue'
import TkPill from './TkPill.vue'

const open = ref(false)
const form = reactive({ name: '', phone: '', role: 'Panitia' as 'Bendahara' | 'Panitia' })
const errors = reactive<Record<string, string>>({})
const removing = ref<Member | null>(null)

function openInvite() {
  Object.keys(errors).forEach((k) => delete errors[k])
  Object.assign(form, { name: '', phone: '', role: 'Panitia' })
  open.value = true
}
function sendInvite() {
  Object.keys(errors).forEach((k) => delete errors[k])
  if (!isValidPhone(form.phone)) errors.phone = 'Nomor HP tidak valid. Contoh: 0812 3456 7890.'
  else if (phoneTaken(form.phone)) errors.phone = 'Nomor ini sudah terdaftar di panitia.'
  if (Object.keys(errors).length) return
  inviteMember({ name: form.name, phone: form.phone, role: form.role })
  open.value = false
  notify(`Undangan dikirim ke ${form.phone.trim()} sebagai ${form.role}.`)
}
function confirmRemove() {
  if (!removing.value) return
  const pending = removing.value.status === 'Diundang'
  removeMember(removing.value.id)
  notify(pending ? 'Undangan dibatalkan.' : `${removing.value.name} dikeluarkan dari panitia.`)
  removing.value = null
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
        v-model="m.role"
        class="role-select"
        :aria-label="`Peran ${m.name}`"
        @change="notify(`Peran ${m.name} diubah menjadi ${m.role}.`)"
      >
        <option>Bendahara</option>
        <option>Panitia</option>
      </select>
      <button v-if="m.role !== 'Owner'" class="text-button danger" @click="removing = m">
        {{ m.status === 'Diundang' ? 'Batalkan undangan' : 'Keluarkan' }}
      </button>
      <span v-else class="muted-note">Pemilik tidak dapat dikeluarkan</span>
    </div>
  </TkCard>

  <TkModal
    :open="open"
    title="Undang anggota"
    description="Undangan dikirim ke nomor HP. Anggota masuk dengan akun MasjidGo miliknya."
    icon="user"
    @close="open = false"
  >
    <div class="form-grid single">
      <TkField label="Nama (opsional)"
        ><input v-model="form.name" placeholder="Nama calon anggota"
      /></TkField>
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
      <TkBtn icon="send" @click="sendInvite">Kirim undangan</TkBtn>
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
