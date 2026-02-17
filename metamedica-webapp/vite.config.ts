import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import path from 'path'

import tailwindcss from '@tailwindcss/vite'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [vue(), tailwindcss()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, 'src'),
    },
  },
  server: {
    proxy: {
      '/api': {
        target: 'http://localhost:8080', // The URL of your metamedica-auth-go backend
        changeOrigin: true,
      },
      '/v1': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/authorize': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/notifications-api': {
        target: 'http://localhost:3001',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/notifications-api/, ''),
      },
      '/search-api': {
        target: 'http://localhost:8082',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/search-api/, ''),
      },
      '/login': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/static': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/css': {
        target: 'http://localhost:8080', // Common static folder guess
        changeOrigin: true,
      },
      '/js': {
        target: 'http://localhost:8080', // Common static folder guess
        changeOrigin: true,
      },
      '/images': {
        target: 'http://localhost:8080', // Common static folder guess
        changeOrigin: true,
      },
    },
  },
})
