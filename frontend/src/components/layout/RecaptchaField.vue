
<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

declare global {
  interface Window {
    grecaptcha?: {
      ready: (callback: () => void) => void
      render: (
        container: HTMLElement,
        options: {
          sitekey: string
          theme?: 'light' | 'dark'
          callback?: (token: string) => void
          'expired-callback'?: () => void
          'error-callback'?: () => void
        },
      ) => number
      reset: (widgetId?: number) => void
    }
  }
}

const RECAPTCHA_SCRIPT_SRC = 'https://www.google.com/recaptcha/api.js?render=explicit&hl=id'
const RECAPTCHA_POLL_INTERVAL_MS = 150
const RECAPTCHA_LOAD_TIMEOUT_MS = 10_000

// Promise dibuat di luar komponen agar dapat digunakan bersama
// oleh halaman Login, Register, dan Verify Email.
let scriptPromise: Promise<void> | null = null

function hasRecaptchaRender(): boolean {
  return typeof window.grecaptcha?.render === 'function'
}

function loadRecaptcha(): Promise<void> {
  if (hasRecaptchaRender()) {
    return Promise.resolve()
  }

  if (scriptPromise) {
    return scriptPromise
  }

  scriptPromise = new Promise<void>((resolve, reject) => {
    let settled = false
    let readyRegistered = false
    let pollTimer: number | null = null
    let timeoutTimer: number | null = null
    let scriptEl: HTMLScriptElement | null = null
    let createdScript = false

    const cleanup = () => {
      if (pollTimer !== null) {
        window.clearInterval(pollTimer)
        pollTimer = null
      }
      if (timeoutTimer !== null) {
        window.clearTimeout(timeoutTimer)
        timeoutTimer = null
      }
      if (scriptEl) {
        scriptEl.removeEventListener('load', handleScriptLoad)
        scriptEl.removeEventListener('error', handleScriptError)
      }
    }

    const succeed = () => {
      if (settled) return
      settled = true
      cleanup()
      resolve()
    }

    const fail = (reason: string, removeBrokenScript = false) => {
      if (settled) return
      settled = true
      cleanup()
      if (removeBrokenScript && createdScript && scriptEl?.parentNode) {
        scriptEl.parentNode.removeChild(scriptEl)
      }
      scriptPromise = null
      reject(new Error(reason))
    }

    const tryReady = () => {
      if (settled) return
      if (hasRecaptchaRender()) {
        succeed()
        return
      }
      if (!readyRegistered && typeof window.grecaptcha?.ready === 'function') {
        readyRegistered = true
        window.grecaptcha.ready(() => {
          if (hasRecaptchaRender()) {
            succeed()
          }
        })
      }
    }

    const handleScriptLoad = () => {
      tryReady()
    }

    const handleScriptError = () => {
      fail('Gagal memuat captcha', true)
    }

    const existing = document.querySelector<HTMLScriptElement>(
      'script[data-masjidgo-recaptcha], script[src*="google.com/recaptcha/api.js"]',
    )

    if (existing) {
      scriptEl = existing
    } else {
      const script = document.createElement('script')
      script.src = RECAPTCHA_SCRIPT_SRC
      script.async = true
      script.defer = true
      script.dataset.masjidgoRecaptcha = 'true'
      createdScript = true
      scriptEl = script
    }

    scriptEl.addEventListener('load', handleScriptLoad)
    scriptEl.addEventListener('error', handleScriptError)

    if (createdScript) {
      document.head.appendChild(scriptEl)
    }

    tryReady()

    pollTimer = window.setInterval(tryReady, RECAPTCHA_POLL_INTERVAL_MS)
    timeoutTimer = window.setTimeout(() => {
      fail('API reCAPTCHA tidak siap dalam batas waktu')
    }, RECAPTCHA_LOAD_TIMEOUT_MS)
  })

  return scriptPromise
}

const props = withDefaults(
  defineProps<{
    modelValue: string
    siteKey?: string
    theme?: 'light' | 'dark'
  }>(),
  {
    siteKey:
      import.meta.env.VITE_RECAPTCHA_SITE_KEY ||
      '6Lc6fzwuAAAAAE90g34suPNlvWKr4FxXcG7RHqej',
    theme: 'light',
  },
)

const emit = defineEmits<{
  'update:modelValue': [token: string]
}>()

const container = ref<HTMLElement | null>(null)
const errorMessage = ref('')
const isLoading = ref(true)

let widgetId: number | null = null
let renderVersion = 0
let isUnmounted = false

async function renderWidget() {
  const currentVersion = ++renderVersion

  if (!container.value || isUnmounted) return

  if (!props.siteKey) {
    isLoading.value = false
    errorMessage.value = 'Site key captcha belum diatur.'
    return
  }

  isLoading.value = true
  errorMessage.value = ''

  try {
    await loadRecaptcha()

    // Jangan render jika komponen sudah dilepas atau prosesnya sudah diganti.
    if (
      isUnmounted ||
      currentVersion !== renderVersion ||
      !container.value ||
      !window.grecaptcha?.render
    ) {
      return
    }

    container.value.innerHTML = ''

    widgetId = window.grecaptcha.render(container.value, {
      sitekey: props.siteKey,
      theme: props.theme,
      callback: (token) => {
        if (isUnmounted || currentVersion !== renderVersion) return

        errorMessage.value = ''
        emit('update:modelValue', token)
      },
      'expired-callback': () => {
        emit('update:modelValue', '')
      },
      'error-callback': () => {
        errorMessage.value = 'Captcha gagal dimuat. Muat ulang halaman lalu coba lagi.'
        emit('update:modelValue', '')
      },
    })

    isLoading.value = false
  } catch {
    if (isUnmounted || currentVersion !== renderVersion) return

    isLoading.value = false
    errorMessage.value =
      'Captcha tidak dapat dimuat. Periksa koneksi internet lalu muat ulang halaman.'
  }
}

function reset() {
  if (widgetId !== null && window.grecaptcha) {
    window.grecaptcha.reset(widgetId)
  }

  emit('update:modelValue', '')
}

watch(
  () => props.siteKey,
  () => {
    if (widgetId !== null && window.grecaptcha) {
      window.grecaptcha.reset(widgetId)
    }

    widgetId = null

    if (container.value) {
      container.value.innerHTML = ''
    }

    void renderWidget()
  },
)

onMounted(() => {
  void renderWidget()
})

onBeforeUnmount(() => {
  isUnmounted = true
  renderVersion++
  emit('update:modelValue', '')
})

defineExpose({ reset })
</script>

<template>
  <div>
    <div ref="container" class="min-h-[78px]" />

    <p v-if="isLoading" class="text-xs text-text-muted">Memuat captcha…</p>
    <p v-else-if="errorMessage" class="callout callout-warning text-xs" role="alert">
      {{ errorMessage }}
    </p>
  </div>
</template>
