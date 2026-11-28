<script setup lang="ts">
import { ref, onMounted } from 'vue'

const emit = defineEmits<{
  (e: 'verified', token: string): void
}>()

const siteKey = import.meta.env.VITE_TURNSTILE_SITE_KEY || ''
const containerRef = ref<HTMLDivElement | null>(null)
const isVerified = ref(false)

onMounted(() => {
  // If siteKey is not configured (backend CAPTCHA_ENABLED=false), automatically emit simulated token
  if (!siteKey) {
    isVerified.value = true
    emit('verified', 'simulated_captcha_token')
    return
  }

  // If siteKey exists, dynamically load Cloudflare Turnstile script
  if (!(window as unknown as { turnstile?: unknown }).turnstile) {
    const script = document.createElement('script')
    script.src = 'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit'
    script.async = true
    script.defer = true
    script.onload = () => renderTurnstile()
    document.head.appendChild(script)
  } else {
    renderTurnstile()
  }
})

function renderTurnstile() {
  const turnstile = (window as unknown as {
    turnstile?: {
      render: (
        element: HTMLElement,
        options: {
          sitekey: string
          callback: (token: string) => void
          'error-callback'?: () => void
        }
      ) => void
    }
  }).turnstile

  if (turnstile && containerRef.value) {
    turnstile.render(containerRef.value, {
      sitekey: siteKey,
      callback: (token: string) => {
        isVerified.value = true
        emit('verified', token)
      },
      'error-callback': () => {
        isVerified.value = false
      },
    })
  }
}
</script>

<template>
  <div class="my-2">
    <div v-if="siteKey" ref="containerRef" class="flex justify-center"></div>
    <div
      v-else
      class="text-xs text-content-secondary bg-slate-50 border border-line rounded px-3 py-1.5 flex items-center gap-1.5"
    >
      <span class="w-2 h-2 rounded-full bg-semantic-success"></span>
      <span>Proteksi Bot Aktif (Mode Otomatis)</span>
    </div>
  </div>
</template>
