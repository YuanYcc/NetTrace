import { defineConfig } from '@playwright/test'
import { existsSync } from 'node:fs'

export default defineConfig({
  testDir: './tests',
  workers: 1,
  retries: 0,
  timeout: 30_000,
  use: {
    baseURL:'http://127.0.0.1:4319',
    viewport:{width:1152,height:760},
    reducedMotion:'reduce',
    launchOptions: process.env.NETTRACE_CHROMIUM_PATH ? {executablePath:process.env.NETTRACE_CHROMIUM_PATH} : existsSync('/usr/lib/chromium/chromium') ? {executablePath:'/usr/bin/chromium'} : {},
  },
  webServer: {
    command:'go run -tags uitest ../cmd/uitest',
    url:'http://127.0.0.1:4319',
    timeout: 120_000,
    reuseExistingServer:false,
  },
})
