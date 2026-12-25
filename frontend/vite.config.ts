import { writeFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [
    vue(),
    {
      name: 'keep-dist-dir',
      closeBundle() {
        writeFileSync(resolve(__dirname, 'dist/.gitkeep'), '')
      },
    },
  ],
  build: {
    emptyOutDir: true,
    chunkSizeWarningLimit: 1000,
  },
  clearScreen: false,
  server: {
    strictPort: true,
  },
})
