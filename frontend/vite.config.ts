import { writeFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

const mobileEntry = {
  name: 'mobile-entry',
  transformIndexHtml: {
    order: 'pre' as const,
    handler: (html: string) =>
      html
        .replace('/src/main.ts', '/src/mobile.ts')
        .replace(
          'initial-scale=1.0',
          'initial-scale=1.0, viewport-fit=cover, interactive-widget=resizes-content',
        ),
  },
}

export default defineConfig(({ mode }) => ({
  plugins: [
    vue(),
    ...(mode === 'mobile' ? [mobileEntry] : []),
    {
      name: 'keep-dist-dir',
      closeBundle() {
        if (mode === 'mobile') return
        writeFileSync(resolve(__dirname, 'dist/.gitkeep'), '')
      },
    },
  ],
  build: {
    outDir: mode === 'mobile' ? 'dist-mobile' : 'dist',
    emptyOutDir: true,
    chunkSizeWarningLimit: 1000,
  },
  clearScreen: false,
  server: {
    strictPort: true,
  },
}))
