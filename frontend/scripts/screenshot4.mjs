// 截图：管理后台用户管理（系统账号/在线/登录IP/删除）+ 群组管理（成员）
import { chromium } from 'playwright'
import path from 'node:path'
import fs from 'node:fs'

const BASE = process.env.BASE || 'http://127.0.0.1:18102'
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
  const names = ['张同学', '李同学', '王同学']
  const created = []
  for (let i = 0; i < names.length; i++) {
    const u = await api('/api/auth/register', 'POST', {
      username: 'stu_' + i + '_' + suffix,
      nickname: names[i],
      password: '123456'
    })
    const login = await api('/api/auth/login', 'POST', { username: u.user.username, password: '123456' })
    created.push({ id: u.user.id, username: u.user.username, token: login.token })
  }
  // 所有用户注册完成后再建群，其余人加入
  const g = await api('/api/groups', 'POST', { name: '高一(3)班', description: '班级群' }, created[0].token)
  for (let j = 1; j < created.length; j++) {
    await api('/api/groups/join', 'POST', { groupId: g.id }, created[j].token)
  }

  const admin = await api('/api/auth/login', 'POST', { username: 'admin', password: 'admin123' })
  const browser = await chromium.launch({ channel: 'chrome', headless: true })
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const page = await ctx.newPage()
  await page.addInitScript((t) => localStorage.setItem('token', t), admin.token)
  await page.goto(BASE + '/admin')
  await page.waitForTimeout(2500)

  await page.getByText('用户管理', { exact: true }).click()
  await page.waitForTimeout(800)
  await page.screenshot({ path: path.join(OUT, 'admin-users.png') })
  console.log('admin-users.png saved')

  await page.getByText('群组管理', { exact: true }).click()
  await page.waitForTimeout(800)
  await page.screenshot({ path: path.join(OUT, 'admin-groups.png') })
  console.log('admin-groups.png saved')

  // 打开群成员
  await page.getByRole('button', { name: '成员' }).first().click()
  await page.waitForTimeout(800)
  await page.screenshot({ path: path.join(OUT, 'admin-group-members.png') })
  console.log('admin-group-members.png saved')

  await browser.close()
}

main().catch((e) => {
  console.error('FAILED:', e)
  process.exit(1)
})
