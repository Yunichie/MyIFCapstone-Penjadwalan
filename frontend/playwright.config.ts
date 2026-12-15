import { defineConfig, devices } from '@playwright/test'

// E2E against the real backend (FT3). The backend must already be running with test data;
// see "Tes E2E" in README.md. The dev server proxies /api to API_TARGET.
const baseURL = process.env.E2E_BASE_URL ?? 'http://localhost:5173'

export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: [['list'], ['html', { open: 'never' }]],
  use: {
    baseURL,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: process.env.E2E_BASE_URL
    ? undefined
    : {
        command: 'npm run dev -- --port 5173 --strictPort',
        url: baseURL,
        reuseExistingServer: true,
        env: { API_TARGET: process.env.API_TARGET ?? 'http://localhost:8111' },
      },
})