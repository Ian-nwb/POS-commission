import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { VitePWA } from 'vite-plugin-pwa'

export default defineConfig({
  plugins: [
    react(),
    tailwindcss(),
    // The register keeps working with no connection: the whole app, both WASM files included, is
    // cached. Updates wait until the shift is closed (see src/pos/PosApp.jsx).
    VitePWA({
      registerType: 'prompt',
      injectRegister: false,
      manifest: {
        name: 'POS register',
        short_name: 'POS',
        start_url: '/pos',
        scope: '/',
        display: 'standalone',
        background_color: '#F6F7F9',
        theme_color: '#1B4D7E',
        icons: [{ src: '/favicon.svg', sizes: 'any', type: 'image/svg+xml' }],
      },
      workbox: {
        globPatterns: ['**/*.{js,css,html,svg,wasm,woff,woff2}'],
        maximumFileSizeToCacheInBytes: 16 * 1024 * 1024,
        // The first install takes over the open page at once, so it works offline without a reload.
        clientsClaim: true,
        navigateFallback: '/index.html',
        navigateFallbackDenylist: [/^\/api\//],
      },
    }),
  ],
  resolve: { alias: { '@': '/src' } },
  optimizeDeps: { exclude: ['@sqlite.org/sqlite-wasm'] },
  worker: { format: 'es' },
  server: {
    port: 5173,
    proxy: { '/api': 'http://localhost:8080' },
  },
})
