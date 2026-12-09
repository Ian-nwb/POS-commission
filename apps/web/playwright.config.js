import { defineConfig } from '@playwright/test'

// End-to-end tests run against a production build (the service worker only exists there) and a
// running API with seed data. See e2e/README.md.
export default defineConfig({
  testDir: 'e2e',
  timeout: 5 * 60_000,
  workers: 1,
  use: { baseURL: process.env.E2E_BASE_URL ?? 'http://localhost:4173', viewport: { width: 1366, height: 768 } },
  webServer: process.env.E2E_BASE_URL ? undefined : { command: 'npm run build && npx vite preview --port 4173 --strictPort', port: 4173, reuseExistingServer: true, timeout: 120_000 },
})
