import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import { execFileSync } from 'node:child_process'

export default defineConfig(({ mode }) => ({
  plugins: [react()],
  base: './',
  define: {
    __EXAMPLE__: ['development', 'showcase'].includes(mode)
      ? execFileSync('go', ['run', '../cmd/showcase'], { encoding: 'utf8' }).trim()
      : 'null',
  },
  build: { target: 'es2021', sourcemap: false, assetsInlineLimit: 4096 },
}))
