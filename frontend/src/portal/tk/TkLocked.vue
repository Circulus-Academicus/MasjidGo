<script setup lang="ts">
import { useRouter } from 'vue-router'
import TkIcon from './TkIcon.vue'
import TkCard from './TkCard.vue'
import TkBtn from './TkBtn.vue'
withDefaults(defineProps<{ text: string; cta?: string }>(), { cta: 'Lihat status KYC' })
const router = useRouter()
</script>
<template>
  <TkCard class="locked">
    <div class="locked-icon"><TkIcon name="lock" /></div>
    <div>
      <h3>Verifikasi diperlukan</h3>
      <p>{{ text }}</p>
    </div>
    <TkBtn variant="outline" icon="arrow" @click="router.push('/takmir/kyc')">{{ cta }}</TkBtn>
  </TkCard>
</template>
