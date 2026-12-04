// 截图脚本：登录页 / 聊天页 / 管理后台（真实浏览器）
import { chromium } from 'playwright'
import path from 'node:path'
import fs from 'node:fs'

const BASE = process.env.BASE || 'http://127.0.0.1:18095'
const OUT = path.resolve(process.cwd(), '..', 'screenshots')
fs.mkdirSync(OUT, { recursive: true })

async function api(p, method, body) {
  const headers = {}
  if (body) headers['Content-Type'] = 'application/json'
  const res = await fetch(BASE + p, { method, headers, body: body ? JSON.stringify(body) : undefined })
  const text = await res.text()
  return text ? JSON.parse(text) : {}
}

async function main() {
  const browser = await chromium.launch({ channel: 'chrome', headless: true })
  const suffix = Date.now()
  const vp = { width: 1440, height: 900 }

  // 登录页
  const c1 = await browser.newContext({ viewport: vp })
  const p1 = await c1.newPage()
  await p1.goto(BASE + '/login')
  await p1.waitForTimeout(700)
  await p1.screenshot({ path: path.join(OUT, 'login.png') })
  console.log('login.png saved')

  // 注册两个用户并建立好友
  const a = await api('/api/auth/register', 'POST', { username: 'shot_a_' + suffix, nickname: '林小雨', password: '123456' })
  const b = await api('/api/auth/register', 'POST', { username: 'shot_b_' + suffix, nickname: '陈默', password: '123456' })
  await api('/api/friends/request', 'POST', { to: b.user.id, message: 'hi' })
  // 好友申请需要 token，重新用 token 版请求
  await fetch(BASE + '/api/friends/request', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + a.token },
    body: JSON.stringify({ to: b.user.id, message: 'hi' })
  })
  const reqs = await fetch(BASE + '/api/friends/requests', {
    headers: { Authorization: 'Bearer ' + b.token }
  }).then((r) => r.json())
  await fetch(BASE + '/api/friends/accept', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + b.token },
    body: JSON.stringify({ requestId: reqs[0].id })
  })

  // 聊天页
  const c2 = await browser.newContext({ viewport: vp })
  const p2 = await c2.newPage()
  await p2.addInitScript((t) => localStorage.setItem('token', t), a.token)
  await p2.goto(BASE + '/chat')
  await p2.waitForTimeout(2000)
  await p2.getByText('陈默', { exact: true }).first().click()
  await p2.waitForTimeout(500)
  await p2.getByPlaceholder('输入消息').fill('你好，这是黑金风格的聊天室')
  await p2.getByRole('button', { name: /发送/ }).click()
  await p2.waitForTimeout(400)
  await p2.getByPlaceholder('输入消息').fill('金色只做线条和主操作，克制才是奢华')
  await p2.getByRole('button', { name: /发送/ }).click()
  await p2.waitForTimeout(1200)
  await p2.screenshot({ path: path.join(OUT, 'chat.png') })
  console.log('chat.png saved')

  // 管理后台
  const admin = await api('/api/auth/login', 'POST', { username: 'admin', password: 'admin123' })
  const c3 = await browser.newContext({ viewport: vp })
  const p3 = await c3.newPage()
  await p3.addInitScript((t) => localStorage.setItem('token', t), admin.token)
  await p3.goto(BASE + '/admin')
  await p3.waitForTimeout(3000)
  await p3.screenshot({ path: path.join(OUT, 'admin.png') })
  console.log('admin.png saved')

  await browser.close()
}

main().catch((e) => {
  console.error('SCREENSHOT FAILED:', e)
  process.exit(1)
})
