import { fileURLToPath, URL } from 'node:url'

import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueDevTools from 'vite-plugin-vue-devtools'

// https://vite.dev/config/
export default defineConfig({
  plugins: [
    vue(),
    vueDevTools(),
  ],
  server: {
    host: '0.0.0.0',
    port: 5173,
    proxy: {
      // 开发环境统一代理后端 API，避免前端直连不同端口产生跨域问题。
      '/api': {
        target: process.env.VITE_BACKEND_URL || 'http://127.0.0.1:10086',
        changeOrigin: true,
      },
      // 同步代理 Swagger 文档入口，便于前端域名下直接联调接口文档。
      '/swagger': {
        target: process.env.VITE_BACKEND_URL || 'http://127.0.0.1:10086',
        changeOrigin: true,
      },
    },
  },
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    },
  },
})
