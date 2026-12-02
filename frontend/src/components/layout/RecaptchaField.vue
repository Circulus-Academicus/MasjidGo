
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

// Promise dibuat di luar komponen agar dapat digunakan bersama
// oleh halaman Login, Register, dan Verify Email.
let scriptPromise: Promise<void> | null = null


function loadScript(): Promise<void> {
  if (window.grecaptcha?.render) return Promise.resolve()

  if (!scriptPromise) {
    scriptPromise = new Promise<void>((resolve, reject) => {
      const existing = document.querySelector<HTMLScriptElement>(
        'script[data-masjidgo-recaptcha]',
      )

      if (existing) {
        // Script mungkin sudah selesai dimuat sebelum komponen ini dibuat.
        if (window.grecaptcha?.render) {
          resolve()
          return
        }

        existing.addEventListener('load', () => resolve(), { once: true })
        existing.addEventListener(
          'error',
          () => reject(new Error('Gagal memuat captcha')),
          { once: true },
        )
        return
      }

      const script = document.createElement('script')
      script.src = 'https://www.google.com/recaptcha/api.js?render=explicit&hl=id'
      script.async = true
      script.defer = true
      script.dataset.masjidgoRecaptcha = 'true'

      script.addEventListener('load', () => resolve(), { once: true })
      script.addEventListener(
        'error',
        () => reject(new Error('Gagal memuat captcha')),
        { once: true },
      )

      document.head.appendChild(script)
    }).catch((error): void => {
      scriptPromise = null
      throw error
    })
  }

  return scriptPromise
}


function waitForRecaptchaReady(): Promise<void> {
  return new Promise((resolve, reject) => {
    const grecaptcha = window.grecaptcha

    if (!grecaptcha?.ready || !grecaptcha.render) {
      reject(new Error('API reCAPTCHA belum tersedia'))
      return
    }

    grecaptcha.ready(resolve)
  })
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
    await loadScript()
    await waitForRecaptchaReady()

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
