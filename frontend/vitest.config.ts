import { fileURLToPath } from 'node:url'

import { defineConfig } from 'vitest/config'

export default defineConfig({
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  test: {
    // Tes saat ini hanya untuk fungsi murni (util), jadi tidak butuh DOM.
    environment: 'node',
    include: ['src/**/__tests__/**/*.spec.ts'],
  },
})
