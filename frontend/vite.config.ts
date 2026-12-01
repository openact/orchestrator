import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Build output goes straight into the Go package's embedded dir, so
// `go:embed static` serves the built SPA.
export default defineConfig({
  plugins: [vue()],
  build: {
    outDir: '../internal/web/static',
    emptyOutDir: true,
    // Fixed filenames keep the embedded assets stable across rebuilds, so the
    // committed static/ does not churn on every frontend change.
    rollupOptions: {
      output: {
        entryFileNames: 'assets/index.js',
        chunkFileNames: 'assets/[name].js',
        assetFileNames: 'assets/[name][extname]',
      },
    },
  },
})
