<script setup lang="ts">
import '../assets/portal.css'
import '../assets/admin.css'
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowRight, Check, Eye, EyeOff, LockKeyhole, Mail, Mosque, ShieldCheck } from '@lucide/vue'
import AppLogo from '../components/AppLogo.vue'
import UiCard from '../components/UiCard.vue'
import UiBadge from '../components/UiBadge.vue'
import UiField from '../components/UiField.vue'
import UiInput from '../components/UiInput.vue'
import UiButton from '../components/UiButton.vue'
import { ui } from '../store'

const router = useRouter()
const visible = ref(false)
const remember = ref(true)
const roles = [
  ['admin', 'Admin Pusat'],
  ['takmir', 'Takmir'],
] as const
const submit = () => {
  ui.loggedIn = true
  router.push(ui.role === 'admin' ? '/admin/dashboard' : '/takmir/ringkasan')
}
</script>
<template>
  <div class="adm">
    <main class="login-page">
      <div class="login-brand"><AppLogo /></div>
      <UiCard class="login-card">
        <UiBadge tone="green"
          ><template #icon><ShieldCheck :size="14" /></template
          >{{ ui.role === 'admin' ? 'Portal Admin Terverifikasi' : 'Portal Takmir' }}</UiBadge
        >
        <div class="login-symbol"><Mosque :size="34" /></div>
        <h1>Selamat Datang Kembali</h1>
        <p>
          {{
            ui.role === 'admin'
              ? 'Masuk untuk mengelola ekosistem MasjidGo.'
              : 'Masuk untuk mengelola operasional masjid Anda.'
          }}
        </p>
        <div class="role-switch" role="group" aria-label="Pilih portal (khusus demo)">
          <button
            v-for="r in roles"
            :key="r[0]"
            type="button"
            :class="{ active: ui.role === r[0] }"
            :aria-pressed="ui.role === r[0]"
            @click="ui.role = r[0]"
          >
            {{ r[1] }}
          </button>
        </div>
        <small class="role-hint"
          >Mode demo. Di aplikasi sungguhan, portal ditentukan dari akun (JWT), bukan dipilih
          manual.</small
        >
        <form @submit.prevent="submit">
          <UiField label="Email"
            ><template #icon><Mail :size="13" /></template
            ><UiInput
              :placeholder="ui.role === 'admin' ? 'admin@masjidgo.id' : 'takmir@masjidagung.id'"
              type="email"
          /></UiField>
          <UiField label="Password"
            ><template #icon><LockKeyhole :size="13" /></template>
            <div class="password-wrap">
              <UiInput placeholder="Masukkan password" :type="visible ? 'text' : 'password'" />
              <button
                type="button"
                :aria-label="visible ? 'Sembunyikan password' : 'Tampilkan password'"
                @click="visible = !visible"
              >
                <EyeOff v-if="visible" :size="18" /><Eye v-else :size="18" />
              </button>
            </div>
          </UiField>
          <label class="check-label">
            <input v-model="remember" type="checkbox" />
            <span><Check :size="13" /></span>
            Ingat Saya
          </label>
          <UiButton type="submit" class="full"
            ><template #icon><ArrowRight :size="17" /></template>Masuk</UiButton
          >
        </form>
      </UiCard>
      <div class="secure-note"><LockKeyhole :size="13" /> Dilindungi enkripsi end-to-end</div>
      <div class="gold-orbit orbit-one" />
      <div class="gold-orbit orbit-two" />
    </main>
  </div>
</template>
