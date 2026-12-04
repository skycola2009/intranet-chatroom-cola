// 截图：网站首屏（桌面 + 移动）
import { chromium } from 'playwright'
import path from 'node:path'
import fs from 'node:fs'

const BASE = process.env.BASE || 'http://127.0.0.1:18107'
const OUT = path.resolve(process.cwd(), '..', 'screenshots')
fs.mkdirSync(OUT, { recursive: true })

async function main() {
  const browser = await chromium.launch({ channel: 'chrome', headless: true })

  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const page = await ctx.newPage()
  page.on('console', (m) => {
    if (m.type() === 'error') console.log('[console]', m.text())
  })
  page.on('pageerror', (e) => console.log('[pageerror]', e.message))
  await page.goto(BASE + '/')
  await page.waitForTimeout(2800)
  await page.screenshot({ path: path.join(OUT, 'landing.png') })
  console.log('landing.png saved')

  const ctx2 = await browser.newContext({ viewport: { width: 390, height: 844 } })
  const p2 = await ctx2.newPage()
  await p2.goto(BASE + '/')
  await p2.waitForTimeout(1500)
  await p2.screenshot({ path: path.join(OUT, 'landing-mobile.png') })
  console.log('landing-mobile.png saved')

  await browser.close()
}

main().catch((e) => {
  console.error('FAILED:', e)
  process.exit(1)
})
