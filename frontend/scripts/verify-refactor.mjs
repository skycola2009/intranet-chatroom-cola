import { chromium } from 'playwright'
import path from 'path'
import fs from 'fs'
import { fileURLToPath } from 'url'

const BASE = process.env.BASE || 'http://127.0.0.1:18120'
const outDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../screenshots')
fs.mkdirSync(outDir, { recursive: true })

const browser = await chromium.launch({ channel: 'chrome', headless: true })
const page = await browser.newPage({ viewport: { width: 1440, height: 900 } })
page.on('console', (m) => {
  if (m.type() === 'error') console.log('browser-error:', m.text())
})

await page.goto(BASE + '/', { waitUntil: 'networkidle' })
await page.waitForTimeout(1800)

const canvas = await page.evaluate(() => {
  const c = document.querySelector('canvas.particle-canvas')
  if (!c) return null
  return { w: c.width, h: c.height, cw: c.clientWidth, ch: c.clientHeight }
})
console.log('particleCanvas=', JSON.stringify(canvas))

// 右下角移动鼠标，验证视差/倾斜变量
await page.mouse.move(1200, 700)
await page.waitForTimeout(600)
const vars = await page.evaluate(() => {
  const v = document.querySelector('.hero-visual')
  return v ? { px: v.style.getPropertyValue('--px'), py: v.style.getPropertyValue('--py') } : null
})
console.log('parallaxVars=', JSON.stringify(vars))

await page.screenshot({ path: path.join(outDir, 'landing-refactor.png') })

// 点击「了解功能」
await page.getByRole('button', { name: /了解功能/ }).click()
await page.waitForTimeout(1200)
const scrollY = await page.evaluate(() => window.scrollY)
console.log('featureScrollY=', scrollY)

// 悬停第一行功能，验证金条
await page.locator('.feat').first().hover()
await page.waitForTimeout(500)
await page.screenshot({ path: path.join(outDir, 'landing-features-refactor.png') })

await browser.close()
console.log('DONE')
