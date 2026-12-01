import { fileURLToPath, URL } from 'node:url'

import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// Backend origin used by the dev proxy. Inside docker-compose the backend runs as
// the `backend` service (see docker-compose.yml); running `bun run dev` locally it
// is the Go server started with `go run ./cmd/server`.
const backendOrigin = process.env.VITE_BACKEND_ORIGIN ?? 'http://localhost:8080'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    host: true,
    port: 5173,
    proxy: {
      // The browser only ever talks to /api/*; Vite forwards it to the backend.
      '/api': {
        target: backendOrigin,
        changeOrigin: true,
      },
    },
  },
})
