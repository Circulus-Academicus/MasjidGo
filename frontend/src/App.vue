<script setup lang="ts">
import { RouterView } from 'vue-router'

import AppToaster from '@/components/ui/AppToaster.vue'
import SessionTimeoutGuard from '@/components/ui/SessionTimeoutGuard.vue'
</script>

<template>
  <RouterView />

  <AppToaster />

  <SessionTimeoutGuard />
</template>
