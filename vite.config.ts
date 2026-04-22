import { fileURLToPath, URL } from 'node:url'

import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import path from 'node:path'

// https://vite.dev/config/
export default defineConfig({
  plugins: [
    vue(),
    // vueDevTools(),
  ],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  build: {
    rollupOptions: {
      input: {
        index: 'src/pages/index.html',
        privacy: 'src/pages/privacy.html',
        shop: 'src/pages/shop.html',
        aboutUs: 'src/pages/about-us.html',
        sustainability: 'src/pages/sustainability.html',
        customPrinted: 'src/pages/custom-printed.html',
        samples: 'src/pages/samples.html',
        news: 'src/pages/news.html',
        contactUs: 'src/pages/contact-us.html'
      },
    },
  },
})
