import { defineConfig, type Plugin } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

// In `wails dev`, requests go to Vite first and only reach the Go AssetServer handler on 404.
// Vite's SPA fallback would answer /att/* with index.html, so 404 those paths explicitly.
const backendPaths = (): Plugin => ({
  name: 'mintmail-backend-paths',
  configureServer(server) {
    server.middlewares.use((req, res, next) => {
      if (req.url?.startsWith('/att/') || req.url?.startsWith('/draft-att')) {
        res.statusCode = 404
        res.end()
        return
      }
      next()
    })
  },
})

export default defineConfig({
  plugins: [backendPaths(), react(), tailwindcss()],
  build: { chunkSizeWarningLimit: 1500 },
})
