import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    host: '127.0.0.1',
    strictPort: true,
    proxy: {
      // keep browser requests and websocket upgrades on the same origin
      '/rooms': { target: 'http://127.0.0.1:8080', ws: true },
    },
  },
})
