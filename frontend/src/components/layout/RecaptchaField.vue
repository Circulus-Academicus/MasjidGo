<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

declare global {
  interface Window {
    grecaptcha?: {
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

const props = withDefaults(
  defineProps<{
    modelValue: string
    siteKey?: string
    theme?: 'light' | 'dark'
  }>(),
  {
    siteKey: import.meta.env.VITE_RECAPTCHA_SITE_KEY ||
      '6Le-EDsuAAAAAIRITY5UhU7KZM0sPoVYbiu6CKZx',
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
let scriptPromise: Promise<void> | null = null

function loadScript(): Promise<void> {
  if (window.grecaptcha?.render) return Promise.resolve()

  if (!scriptPromise) {
    scriptPromise = new Promise((resolve, reject) => {
      const existing = document.querySelector<HTMLScriptElement>(
        'script[data-masjidgo-recaptcha]',
      )

      if (existing) {
        existing.addEventListener('load', () => resolve(), { once: true })
        existing.addEventListener('error', () => reject(new Error('gagal memuat captcha')), {
          once: true,
        })
        return
      }

      const script = document.createElement('script')
      script.src = 'https://www.google.com/recaptcha/api.js?render=explicit&hl=id'
      script.async = true
      script.defer = true
      script.dataset.masjidgoRecaptcha = 'true'
      script.addEventListener('load', () => resolve(), { once: true })
      script.addEventListener('error', () => reject(new Error('gagal memuat captcha')), {
        once: true,
      })
      document.head.appendChild(script)
    })
  }

  return scriptPromise
}

async function renderWidget() {
  if (!container.value) return

  if (!props.siteKey) {
    isLoading.value = false
    errorMessage.value = 'Site key captcha belum diatur.'
    return
  }

  try {
    await loadScript()

    if (!container.value || !window.grecaptcha?.render) {
      throw new Error('captcha tidak tersedia')
    }

    container.value.innerHTML = ''
    widgetId = window.grecaptcha.render(container.value, {
      sitekey: props.siteKey,
      theme: props.theme,
      callback: (token) => {
        errorMessage.value = ''
        emit('update:modelValue', token)
      },
      'expired-callback': () => emit('update:modelValue', ''),
      'error-callback': () => {
        errorMessage.value = 'Captcha gagal dimuat. Muat ulang halaman lalu coba lagi.'
        emit('update:modelValue', '')
      },
    })
    isLoading.value = false
  } catch {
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
    widgetId = null
    isLoading.value = true
    void renderWidget()
  },
)

onMounted(() => {
  void renderWidget()
})

onBeforeUnmount(() => {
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
