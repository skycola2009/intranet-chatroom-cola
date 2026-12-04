// 验证首屏：标题渲染 + CTA 跳转 + 已登录态
import { chromium } from 'playwright'

const BASE = process.env.BASE || 'http://127.0.0.1:18107'

async function api(p, method, body, token) {
  const headers = {}
  if (body) headers['Content-Type'] = 'application/json'
  if (token) headers['Authorization'] = 'Bearer ' + token
  const res = await fetch(BASE + p, { method, headers, body: body ? JSON.stringify(body) : undefined })
  const text = await res.text()
  return text ? JSON.parse(text) : {}
}

async function main() {
  const browser = await chromium.launch({ channel: 'chrome', headless: true })

  // 未登录：点击 CTA 应到登录页
  const p1 = await (await browser.newContext()).newPage()
  await p1.goto(BASE + '/')
  await p1.waitForTimeout(1200)
  console.log('1) h1 =', (await p1.textContent('h1'))?.trim())
  await p1.getByRole('button', { name: '进入聊天室' }).first().click()
  await p1.waitForTimeout(900)
  console.log('2) 未登录点击后 URL =', new URL(p1.url()).pathname)

  // 已登录：CTA 应到聊天页
  const u = await api('/api/auth/register', 'POST', { username: 'land_' + Date.now(), nickname: '访客', password: '123456' })
  const ctx = await browser.newContext()
  const p2 = await ctx.newPage()
  await p2.addInitScript((t) => localStorage.setItem('token', t), u.token)
  await p2.goto(BASE + '/')
  await p2.waitForTimeout(1200)
  const ctaText = await p2.getByRole('button', { name: /继续聊天|进入聊天室/ }).first().textContent()
  console.log('3) 已登录 CTA 文案 =', ctaText?.trim())
  await p2.getByRole('button', { name: '继续聊天' }).first().click()
  await p2.waitForTimeout(900)
  console.log('4) 已登录点击后 URL =', new URL(p2.url()).pathname)

  await browser.close()
}

main().catch((e) => {
  console.error('FAILED:', e)
  process.exit(1)
})
