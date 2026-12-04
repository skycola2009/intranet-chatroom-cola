// 验证：后台操作日志能加载 + 修改密码弹窗 + 用户管理系统账号标记
import { chromium } from 'playwright'
import path from 'node:path'
import fs from 'node:fs'

const BASE = process.env.BASE || 'http://127.0.0.1:18106'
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
  const suffix = Date.now()
  // 制造几条管理员日志
  const u = await api('/api/auth/register', 'POST', { username: 'logu_' + suffix, nickname: '日志测试', password: '123456' })
  const admin = await api('/api/auth/login', 'POST', { username: 'admin', password: 'admin123' })
  await api('/api/admin/users/' + u.user.id + '/status', 'POST', { status: 'banned' }, admin.token)
  const u2 = await api('/api/auth/register', 'POST', { username: 'logu2_' + suffix, nickname: '日志测试2', password: '123456' })
  await api('/api/admin/users/' + u2.user.id, 'DELETE', null, admin.token)

  const browser = await chromium.launch({ channel: 'chrome', headless: true })
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const page = await ctx.newPage()
  const errors = []
  page.on('console', (msg) => {
    if (msg.type() === 'error') errors.push(msg.text())
  })
  page.on('pageerror', (e) => errors.push('pageerror: ' + e.message))

  await page.addInitScript((t) => localStorage.setItem('token', t), admin.token)
  await page.goto(BASE + '/admin')
  await page.waitForTimeout(2500)

  // 用户管理
  await page.getByText('用户管理', { exact: true }).click()
  await page.waitForTimeout(800)
  const usersText = await page.textContent('body')
  console.log('1) 用户表含系统账号标记:', (usersText || '').includes('系统账号'))
  await page.screenshot({ path: path.join(OUT, 'admin-users2.png') })

  // 操作日志
  await page.getByText('操作日志', { exact: true }).click()
  await page.waitForTimeout(1000)
  const rowCount = await page.locator('.el-table__row').count()
  console.log('2) 操作日志表格行数:', rowCount)
  await page.screenshot({ path: path.join(OUT, 'admin-logs.png') })
  console.log('admin-logs.png saved')

  // 修改密码弹窗
  await page.getByText('修改密码', { exact: true }).click()
  await page.waitForTimeout(800)
  await page.screenshot({ path: path.join(OUT, 'admin-change-password.png') })
  console.log('admin-change-password.png saved')

  console.log('3) 浏览器错误数:', errors.length)
  errors.slice(0, 5).forEach((e) => console.log('   [error]', e))

  await browser.close()
}

main().catch((e) => {
  console.error('FAILED:', e)
  process.exit(1)
})
