import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';
import { VitePWA } from 'vite-plugin-pwa';

export default defineConfig({
  test: { environment: 'jsdom', setupFiles: './src/test/setup.ts' },
  plugins: [
    react(),
    // Precaches static build assets only; API responses are never cached.
    VitePWA({
      registerType: 'autoUpdate',
      manifest: {
        name: 'SaySpend',
        short_name: 'SaySpend',
        display: 'standalone',
        theme_color: '#F3F0F8',
        background_color: '#F3F0F8',
        icons: [
          { src: '/icons/icon-192.png', sizes: '192x192', type: 'image/png' },
          { src: '/icons/icon-512.png', sizes: '512x512', type: 'image/png' },
          { src: '/icons/icon-512.png', sizes: '512x512', type: 'image/png', purpose: 'maskable' },
        ],
      },
      workbox: { globPatterns: ['**/*.{js,css,html,png,woff2}'], navigateFallbackDenylist: [/^\/api\//] },
    }),
  ],
});
