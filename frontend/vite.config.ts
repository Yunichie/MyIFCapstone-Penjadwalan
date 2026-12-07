// vite.config.ts — pengembangan dengan mock: /api diteruskan ke Prism (4010);
// dengan backend sungguhan: API_TARGET=http://localhost:8111
import { defineConfig, loadEnv } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const target = env.API_TARGET || 'http://localhost:4010'
  return {
    plugins: [react()],
    server: { proxy: { '/api': { target, changeOrigin: true } } },
  }
})