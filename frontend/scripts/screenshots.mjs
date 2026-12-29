// Render the production UI from local build files. No app checks, DNS or remote assets.
import { chromium } from '@playwright/test'
import { execFileSync } from 'node:child_process'
import { existsSync, mkdirSync } from 'node:fs'
import path from 'node:path'

const fixture = JSON.parse(execFileSync('go', ['run', '../cmd/showcase'], { encoding: 'utf8' }))
const output = '../docs/images'
mkdirSync(output, { recursive: true })
const browser = await chromium.launch(existsSync('/usr/bin/chromium') ? { executablePath: '/usr/bin/chromium' } : {})
try {
  const page = await browser.newPage({
    viewport: { width: 1152, height: 765 },
    deviceScaleFactor: 1.5,
    reducedMotion: 'reduce',
    locale: 'zh-CN',
    timezoneId: 'Asia/Shanghai',
    colorScheme: 'light',
  })
  const origin = 'https://desktop.invalid'
  await page.route('**/*', async route => {
    const url = new URL(route.request().url())
    if (url.origin !== origin) throw Error('Unexpected network request')
    await route.fulfill({ path: path.join('dist', url.pathname === '/' ? 'index.html' : url.pathname) })
  })
  await page.addInitScript(f => {
    window.go = { app: { Session: {
      Info: async () => f.info,
      Example: async () => f.item,
      Export: async () => f.md,
    }}}
  }, fixture)
  await page.goto(origin)
  await page.waitForSelector('.app-choice')
  async function shot(name) {
    await page.evaluate(() => document.fonts.ready)
    await page.screenshot({ path: path.join(output, name + '.png'), animations: 'disabled' })
  }
  await shot('start')
  await page.getByRole('button', { name: '查看示例' }).click()
  await page.waitForSelector('.example-banner')
  await page.setViewportSize({ width: 1152, height: 906 })
  await page.getByRole('button', { name: '耗时' }).click()
  await page.mouse.move(0, 0)
  await page.locator('.stage-detail').filter({ hasText: 'proxy_refused' }).waitFor()
  await shot('example')
} finally {
  await browser.close()
}
