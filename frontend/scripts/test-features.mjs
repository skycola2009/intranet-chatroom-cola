// 验证：好友申请/好友列表实时更新 + 头像上传
import { chromium } from 'playwright'

const BASE = process.env.BASE || 'http://127.0.0.1:18097'

async function api(path, method, body, token) {
  const headers = {}
  if (body) headers['Content-Type'] = 'application/json'
  if (token) headers['Authorization'] = 'Bearer ' + token
  const res = await fetch(BASE + path, { method, headers, body: body ? JSON.stringify(body) : undefined })
  const text = await res.text()
  return { status: res.status, data: text ? JSON.parse(text) : {} }
}

async function reg(name, nick) {
  const r = await api('/api/auth/register', 'POST', { username: name, nickname: nick, password: '123456' })
  return { token: r.data.token, user: r.data.user }
}

async function openChat(browser, token) {
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const page = await ctx.newPage()
  page.on('pageerror', (e) => console.log('[pageerror]', e.message))
  await page.addInitScript((t) => localStorage.setItem('token', t), token)
  await page.goto(BASE + '/chat')
  await page.waitForTimeout(2000)
  return page
}

async function main() {
  const browser = await chromium.launch({ channel: 'chrome', headless: true })
  const suffix = Date.now()
  const a = await reg('fa_' + suffix, 'Alice')
  const b = await reg('fb_' + suffix, 'Bob')

  const pa = await openChat(browser, a.token)
  const pb = await openChat(browser, b.token)

  // Bob 发好友申请（API），Alice 页面应实时出现申请
  await api('/api/friends/request', 'POST', { to: a.user.id, message: 'hi' }, b.token)
  await pa.waitForTimeout(1800)
  const aliceAfterReq = await pa.content()
  const seesRequest = aliceAfterReq.includes('Bob') && aliceAfterReq.includes('同意')
  console.log('1) Alice 实时看到好友申请:', seesRequest)

  // Alice 点同意
  await pa.getByRole('button', { name: '同意' }).first().click()
  await pb.waitForTimeout(1800)

  // Bob 页面应实时出现好友 Alice（不刷新）
  const bobContent = await pb.content()
  console.log('2) Bob 实时看到新好友 Alice:', bobContent.includes('Alice'))

  const aliceContent = await pa.content()
  console.log('3) Alice 好友列表有 Bob:', aliceContent.includes('Bob'))

  // 头像上传
  const png1x1 = Buffer.from(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==',
    'base64'
  )
  const form = new FormData()
  form.append('avatar', new Blob([png1x1], { type: 'image/png' }), 'a.png')
  const upRes = await fetch(BASE + '/api/users/avatar', {
    method: 'POST',
    headers: { Authorization: 'Bearer ' + a.token },
    body: form
  })
  const upData = await upRes.json()
  console.log('4) 头像上传:', upRes.status, upData.avatar)
  if (upData.avatar) {
    const imgRes = await fetch(BASE + upData.avatar)
    console.log('5) 头像可访问:', imgRes.status, imgRes.headers.get('content-type'))
  }

  await browser.close()
}

main().catch((e) => {
  console.error('TEST FAILED:', e)
  process.exit(1)
})
