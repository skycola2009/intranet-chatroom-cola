// 截图：登录页注册模式（验证码）+ 聊天页侧栏标签间距
import { chromium } from 'playwright'
import path from 'node:path'
import fs from 'node:fs'

const BASE = process.env.BASE || 'http://127.0.0.1:18100'
const OUT = path.resolve(process.cwd(), '..', 'screenshots')
fs.mkdirSync(OUT, { recursive: true })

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

  // 登录页 + 注册模式（显示验证码）
  const c1 = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const p1 = await c1.newPage()
  await p1.goto(BASE + '/login')
  await p1.waitForTimeout(600)
  await p1.getByText('没有账号？去注册').click()
  await p1.waitForTimeout(1000)
  await p1.screenshot({ path: path.join(OUT, 'login-captcha.png') })
  console.log('login-captcha.png saved')

  // 聊天页（验证侧栏标签间距）
  const a = await api('/api/auth/register', 'POST', { username: 'ui_' + Date.now(), nickname: '林小雨', password: '123456' })
  const c2 = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const p2 = await c2.newPage()
  await p2.addInitScript((t) => localStorage.setItem('token', t), a.token)
  await p2.goto(BASE + '/chat')
  await p2.waitForTimeout(2000)
  await p2.screenshot({ path: path.join(OUT, 'chat-tabs.png') })
  console.log('chat-tabs.png saved')

  await browser.close()
}

main().catch((e) => {
  console.error('FAILED:', e)
  process.exit(1)
})
