<script setup lang="ts">
import { onMounted } from 'vue'
import { RouterView } from 'vue-router'

import AppToaster from '@/components/ui/AppToaster.vue'
import SessionTimeoutGuard from '@/components/ui/SessionTimeoutGuard.vue'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()

onMounted(() => {
  void auth.hydrate()
})
</script>

<template>
  <RouterView />

  <AppToaster />

  <SessionTimeoutGuard />
</template>
