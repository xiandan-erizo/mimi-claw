import { defineConfig } from 'vite'

export default defineConfig({
  server: {
    hmr: {
      host: 'localhost',
      protocol: 'ws'
    }
  }
})
