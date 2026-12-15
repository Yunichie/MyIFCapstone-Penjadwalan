/// <reference types="vitest/config" />
import { fileURLToPath, URL } from 'node:url'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { defineConfig, loadEnv } from 'vite'

// https://vite.dev/config/
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')

  return {
    plugins: [react(), tailwindcss()],
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
      },
    },
    server: {
      proxy: {
        // API_TARGET di .env.local (tidak di-commit).
        // Kosongkan untuk memakai mock Prism di port 4010.
        '/api': {
          target: env.API_TARGET || 'http://localhost:4010',
          changeOrigin: true,
        },
      },
    },
    test: {
      environment: 'jsdom',
      setupFiles: ['./src/test/setup.ts'],
      // e2e/ is run by Playwright (npm run test:e2e), not Vitest.
      include: ['src/**/*.test.{ts,tsx}'],
    },
  }
})