<script setup lang="ts">
import { ref } from 'vue'
import TkIcon from './TkIcon.vue'
import TkCard from './TkCard.vue'
import TkBtn from './TkBtn.vue'
import TkPill from './TkPill.vue'
import TkPageTitle from './TkPageTitle.vue'

const saved = ref(false)
const cur = ref(''),
  nw = ref(''),
  conf = ref('')
const err = ref('')
const submit = () => {
  err.value = ''
  if (!cur.value) err.value = 'Isi password saat ini.'
  else if (nw.value.length < 8) err.value = 'Password baru minimal 8 karakter.'
  else if (nw.value !== conf.value) err.value = 'Konfirmasi password tidak sama.'
  saved.value = !err.value
}
</script>
<template>
  <TkPageTitle
    title="Akun & Pengaturan"
    subtitle="Kelola informasi akun, akses masjid, dan keamanan password."
  />
  <TkCard class="account-card">
    <div class="account-identity">
      <div class="avatar large">AR</div>
      <div>
        <h2>Arif Rahman</h2>
        <p>Owner · Pengurus Masjid</p>
      </div>
      <TkPill tone="green" icon="check">Akun aktif</TkPill>
    </div>
    <div class="account-details">
      <div><span>Nomor HP</span><b>0812 3344 5566</b></div>
      <div><span>Email</span><b>arif.rahman@gmail.com</b></div>
      <div><span>Peran akun</span><b>Owner</b></div>
      <div><span>Masjid dikelola</span><b>Masjid Agung Surakarta</b></div>
    </div>
    <div class="account-actions">
      <TkBtn variant="outline" icon="edit">Ubah informasi akun</TkBtn>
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
        <label
          >Password saat ini<input
            v-model="cur"
            type="password"
            placeholder="Masukkan password saat ini"
            autocomplete="current-password"
        /></label>
        <label
          >Password baru<input
            v-model="nw"
            type="password"
            placeholder="Minimal 8 karakter"
            autocomplete="new-password"
        /></label>
        <label
          >Konfirmasi password baru<input
            v-model="conf"
            type="password"
            placeholder="Ulangi password baru"
            autocomplete="new-password"
        /></label>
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
      <TkBtn icon="arrow" @click="submit">Reset password</TkBtn>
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
</template>
