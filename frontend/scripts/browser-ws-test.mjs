// 真实浏览器实时消息测试：双方都选中对方后，A 发消息，检查 B 不切换是否实时收到
import { chromium } from 'playwright'

const BASE = process.env.BASE || 'http://127.0.0.1:18094'

async function api(path, method, body, token) {
  const headers = {}
  if (body) headers['Content-Type'] = 'application/json'
  if (token) headers['Authorization'] = 'Bearer ' + token
  const res = await fetch(BASE + path, { method, headers, body: body ? JSON.stringify(body) : undefined })
  const text = await res.text()
  return { status: res.status, data: text ? JSON.parse(text) : {} }
}

async function main() {
  const browser = await chromium.launch({ channel: 'chrome', headless: true })
  const suffix = Date.now()

  const a = await api('/api/auth/register', 'POST', { username: 'bt_a_' + suffix, nickname: 'Alice', password: '123456' })
  const b = await api('/api/auth/register', 'POST', { username: 'bt_b_' + suffix, nickname: 'Bob', password: '123456' })
  const idA = a.data.user.id
  const idB = b.data.user.id
  console.log('注册:', idA, idB)

  await api('/api/friends/request', 'POST', { to: idB, message: 'hi' }, a.data.token)
  const reqs = await api('/api/friends/requests', 'GET', null, b.data.token)
  await api('/api/friends/accept', 'POST', { requestId: reqs.data[0].id }, b.data.token)
  console.log('好友关系已建立')

  async function makePage(name, token) {
    const ctx = await browser.newContext()
    const page = await ctx.newPage()
    const wsLog = []
    page.on('websocket', (ws) => {
      ws.on('framereceived', (f) => wsLog.push(String(f.payload).slice(0, 200)))
    })
    page.on('pageerror', (e) => console.log(`[${name} pageerror]`, e.message))
    await page.addInitScript((t) => localStorage.setItem('token', t), token)
    await page.goto(BASE + '/chat')
    await page.waitForTimeout(2500)
    return { page, wsLog }
  }

  const pa = await makePage('alice', a.data.token)
  const pb = await makePage('bob', b.data.token)

  // 双方都先选中对方
  await pa.page.getByText('Bob', { exact: true }).first().click()
  await pa.page.waitForTimeout(400)
  await pb.page.getByText('Alice', { exact: true }).first().click()
  await pb.page.waitForTimeout(800)

  const before = (await pb.page.content()).includes('realtime-msg-1')

  // Alice 发送消息
  await pa.page.getByPlaceholder('输入消息').fill('realtime-msg-1')
  await pa.page.getByRole('button', { name: '发送' }).click()
  await pa.page.waitForTimeout(2500)

  // 不切换会话，直接检查 Bob 页面
  const after = (await pb.page.content()).includes('realtime-msg-1')

  console.log('发送前 Bob 含消息:', before)
  console.log('发送后 Bob 实时含消息:', after)
  console.log('Bob 收到的 WS 帧(前10):')
  for (const f of pb.wsLog.slice(0, 10)) console.log('  ', f)

  await browser.close()
  if (!after) {
    console.log('\n❌ 实时更新失败：Bob 未实时看到消息')
    process.exit(2)
  }
  console.log('\n✅ 实时更新正常')
}

main().catch((e) => {
  console.error('TEST FAILED:', e)
  process.exit(1)
})
