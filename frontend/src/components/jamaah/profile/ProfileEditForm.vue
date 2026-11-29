<script setup lang="ts">
import { reactive } from 'vue'

import ModalHeader from '@/components/ui/ModalHeader.vue'

type ProfileFields = {
  name: string
  phone: string
  city: string
}

const props = defineProps<{
  profile: ProfileFields
}>()

const emit = defineEmits<{
  save: [payload: ProfileFields]
  close: []
}>()

// Diisi dari profil saat panel dibuka (panel dibuat ulang setiap kali dibuka).
const form = reactive<ProfileFields>({
  name: props.profile.name,
  phone: props.profile.phone,
  city: props.profile.city,
})

function submit() {
  emit('save', { name: form.name, phone: form.phone, city: form.city })
}
</script>

<template>
  <form class="space-y-4 p-5 sm:p-6" @submit.prevent="submit">
    <ModalHeader title="Edit profil" @close="emit('close')" />

    <div>
      <label for="prof-name" class="field-label">Nama lengkap</label>
      <input id="prof-name" v-model="form.name" type="text" class="input" required />
    </div>

    <div>
      <label for="prof-phone" class="field-label">Nomor telepon</label>
      <input id="prof-phone" v-model="form.phone" type="tel" class="input" />
    </div>

    <div>
      <label for="prof-city" class="field-label">Kota / domisili</label>
      <input id="prof-city" v-model="form.city" type="text" class="input" />
    </div>

    <div class="flex justify-end gap-2 pt-2">
      <button type="button" class="btn btn-ghost btn-md" @click="emit('close')">Batal</button>
      <button type="submit" class="btn btn-primary btn-md bg-primary-dark hover:bg-primary-hover">
        Simpan perubahan
      </button>
    </div>
  </form>
</template>
