<script setup lang="ts">
import { reactive, ref } from 'vue'

import { useAuthStore } from '@/stores/auth'

import { usePortalIdentity } from '../identity'
import { notify } from '../tkStore'
import TkBtn from './TkBtn.vue'
import TkCard from './TkCard.vue'
import TkField from './TkField.vue'
import TkIcon from './TkIcon.vue'
import TkModal from './TkModal.vue'
import TkPageTitle from './TkPageTitle.vue'
import TkPill from './TkPill.vue'
import { isValidPhone } from './format'

const auth = useAuthStore()
const me = usePortalIdentity()

/* ---- ubah informasi akun ---- */
const editOpen = ref(false)
const edit = reactive({ name: '', phone: '', city: '' })
const editErr = reactive<Record<string, string>>({})
function openEdit() {
  Object.keys(editErr).forEach((k) => delete editErr[k])
  Object.assign(edit, {
    name: auth.profile.name,
    phone: auth.profile.phone,
    city: auth.profile.city,
  })
  editOpen.value = true
}
function saveEdit() {
  Object.keys(editErr).forEach((k) => delete editErr[k])
  if (!edit.name.trim()) editErr.name = 'Nama wajib diisi.'
  if (edit.phone.trim() && !isValidPhone(edit.phone))
    editErr.phone = 'Nomor HP tidak valid. Contoh: 0812 3456 7890.'
  if (Object.keys(editErr).length) return
  auth.updateProfile({ name: edit.name.trim(), phone: edit.phone.trim(), city: edit.city.trim() })
  editOpen.value = false
  notify('Informasi akun diperbarui.')
}

/* ---- reset password ---- */
const cur = ref('')
const nw = ref('')
const conf = ref('')
const err = ref('')
const saved = ref(false)
const busy = ref(false)
async function submit() {
  err.value = ''
  saved.value = false
  if (!cur.value) err.value = 'Isi password saat ini.'
  else if (nw.value.length < 8) err.value = 'Password baru minimal 8 karakter.'
  else if (nw.value !== conf.value) err.value = 'Konfirmasi password tidak sama.'
  if (err.value) return
  busy.value = true
  const result = await auth.changePassword(cur.value, nw.value)
  busy.value = false
  if (!result.ok) {
    err.value = result.message
    return
  }
  saved.value = true
  cur.value = nw.value = conf.value = ''
  notify('Password berhasil diperbarui.')
}
</script>

<template>
  <TkPageTitle
    title="Akun & Pengaturan"
    subtitle="Kelola informasi akun, akses masjid, dan keamanan password."
  />
  <TkCard class="account-card">
    <div class="account-identity">
      <div class="avatar large">{{ me.initials.value }}</div>
      <div>
        <h2>{{ me.name.value }}</h2>
        <p>{{ me.takmirRole.value }} · Pengurus Masjid</p>
      </div>
      <TkPill tone="green" icon="check">Akun aktif</TkPill>
    </div>
    <div class="account-details">
      <div>
        <span>Nomor HP</span><b>{{ auth.profile.phone || 'Belum diisi' }}</b>
      </div>
      <div>
        <span>Email</span><b>{{ me.email.value }}</b>
      </div>
      <div>
        <span>Peran akun</span><b>{{ me.takmirRole.value }}</b>
      </div>
      <div>
        <span>Masjid dikelola</span><b>{{ me.mosqueName.value }}</b>
      </div>
    </div>
    <div class="account-actions">
      <TkBtn variant="outline" icon="edit" @click="openEdit">Ubah informasi akun</TkBtn>
    </div>
  </TkCard>
  <div class="settings-grid">
    <TkCard>
      <div class="form-section">
        <div class="icon-round"><TkIcon name="lock" /></div>
        <div>
          <h2>Reset password</h2>
          <p>Gunakan password yang berbeda dari akun lainnya.</p>
        </div>
      </div>
      <div class="form-grid single">
        <TkField label="Password saat ini"
          ><input
            v-model="cur"
            type="password"
            placeholder="Masukkan password saat ini"
            autocomplete="current-password"
        /></TkField>
        <TkField label="Password baru"
          ><input
            v-model="nw"
            type="password"
            placeholder="Minimal 8 karakter"
            autocomplete="new-password"
        /></TkField>
        <TkField label="Konfirmasi password baru"
          ><input
            v-model="conf"
            type="password"
            placeholder="Ulangi password baru"
            autocomplete="new-password"
        /></TkField>
      </div>
      <div v-if="err" class="status-banner red" role="alert">
        <TkIcon name="alert" :size="17" />
        <div>
          <b>{{ err }}</b>
        </div>
      </div>
      <div v-if="saved" class="inline-success">
        <TkIcon name="check" :size="17" /><span>Password berhasil diperbarui.</span>
      </div>
      <TkBtn icon="arrow" :disabled="busy" @click="submit">{{
        busy ? 'Menyimpan…' : 'Reset password'
      }}</TkBtn>
    </TkCard>
    <TkCard class="security-note">
      <div class="icon-round pale"><TkIcon name="alert" /></div>
      <div>
        <h3>Jaga keamanan akun</h3>
        <p>
          Jangan membagikan password atau kode verifikasi kepada siapa pun, termasuk pihak yang
          mengatasnamakan MasjidGo.
        </p>
      </div>
    </TkCard>
  </div>

  <TkModal
    :open="editOpen"
    title="Ubah informasi akun"
    description="Email tidak bisa diubah dari sini."
    icon="edit"
    @close="editOpen = false"
  >
    <div class="form-grid single">
      <TkField label="Nama lengkap" :error="editErr.name"><input v-model="edit.name" /></TkField>
      <TkField label="Nomor HP" :error="editErr.phone"
        ><input v-model="edit.phone" inputmode="tel" placeholder="08xx xxxx xxxx"
      /></TkField>
      <TkField label="Kota"><input v-model="edit.city" placeholder="Contoh: Surakarta" /></TkField>
    </div>
    <template #footer>
      <TkBtn variant="outline" @click="editOpen = false">Batal</TkBtn>
      <TkBtn icon="check" @click="saveEdit">Simpan</TkBtn>
    </template>
  </TkModal>
</template>
