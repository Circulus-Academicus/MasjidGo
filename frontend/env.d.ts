/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_API_BASE_URL?: string
  readonly VITE_CAPTCHA_ENABLED?: string
  readonly VITE_RECAPTCHA_SITE_KEY?: string
  readonly VITE_TAKMIR_URL?: string
  readonly VITE_IDLE_TIMEOUT_SECONDS?: string
  readonly VITE_IDLE_WARNING_SECONDS?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
