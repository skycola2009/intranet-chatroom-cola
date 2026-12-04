import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    }
  },
  server: {
    port: 5173,
    proxy: {
      // 开发时把 /api 与 /ws 转发到 Go 后端
      '/api': 'http://127.0.0.1:8080',
      '/ws': { target: 'ws://127.0.0.1:8080', ws: true }
    }
  },
  build: {
    // 构建产物输出到模块根目录的 web/dist，供 Go embed 打包
    outDir: '../web/dist',
    emptyOutDir: true
  }
})
