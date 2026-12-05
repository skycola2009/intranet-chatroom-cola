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

  // 点击「了解功能」应平滑滚动到功能详情
  await page.getByRole('button', { name: '了解功能' }).click()
  await page.waitForTimeout(1400)
  const scrollY = await page.evaluate(() => window.scrollY)
  console.log('点击了解功能后 scrollY =', scrollY)
  await page.screenshot({ path: path.join(OUT, 'landing-features.png') })
  console.log('landing-features.png saved')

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
