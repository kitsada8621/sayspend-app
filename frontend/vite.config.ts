import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';
import { VitePWA } from 'vite-plugin-pwa';

export default defineConfig({
  plugins: [
    react(),
    // Precaches static build assets only; API responses are never cached.
    VitePWA({
      registerType: 'autoUpdate',
      manifest: { name: 'SaySpend', short_name: 'SaySpend', display: 'standalone' },
      workbox: { navigateFallbackDenylist: [/^\/api\//] },
    }),
  ],
});
