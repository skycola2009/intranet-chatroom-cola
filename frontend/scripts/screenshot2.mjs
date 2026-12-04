// 截图验证：群聊消息头像、输入 @ 模糊查询气泡、私聊头像
import { chromium } from 'playwright'
import path from 'node:path'
import fs from 'node:fs'

const BASE = process.env.BASE || 'http://127.0.0.1:18098'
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

async function openChat(browser, token) {
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const page = await ctx.newPage()
  await page.addInitScript((t) => localStorage.setItem('token', t), token)
  await page.goto(BASE + '/chat')
  await page.waitForTimeout(1800)
  return page
}

async function main() {
  const browser = await chromium.launch({ channel: 'chrome', headless: true })
  const suffix = Date.now()
  const a = await api('/api/auth/register', 'POST', { username: 'g_a_' + suffix, nickname: '林小雨', password: '123456' })
  const b = await api('/api/auth/register', 'POST', { username: 'g_b_' + suffix, nickname: '陈默', password: '123456' })

  const group = await api('/api/groups', 'POST', { name: '高一(3)班', description: '班级群' }, a.token)
  await api('/api/groups/join', 'POST', { groupId: group.id }, b.token)
  await api('/api/friends/request', 'POST', { to: b.user.id, message: 'hi' }, a.token)
  const reqs = await api('/api/friends/requests', 'GET', null, b.token)
  await api('/api/friends/accept', 'POST', { requestId: reqs[0].id }, b.token)

  const pa = await openChat(browser, a.token)
  const pb = await openChat(browser, b.token)

  // 双方进入群聊
  for (const page of [pa, pb]) {
    await page.getByRole('tab', { name: '群组' }).click()
    await page.waitForTimeout(300)
    await page.getByText('高一(3)班', { exact: true }).first().click()
    await page.waitForTimeout(600)
  }

  // Bob 先发一条，Alice 再发
  const inputB = pb.getByPlaceholder('输入消息，@提及成员')
  await inputB.fill('收到，准时到')
  await inputB.press('Enter')
  await pb.waitForTimeout(400)

  const inputA = pa.getByPlaceholder('输入消息，@提及成员')
  await inputA.fill('大家好，今晚七点自习')
  await inputA.press('Enter')
  await pa.waitForTimeout(400)
  await inputA.fill('记得带上作业本')
  await inputA.press('Enter')
  await pa.waitForTimeout(800)

  await pa.screenshot({ path: path.join(OUT, 'group-chat.png') })
  console.log('group-chat.png saved')

  // 输入 @ 触发模糊查询气泡
  await inputA.fill('@')
  await pa.waitForTimeout(500)
  await pa.screenshot({ path: path.join(OUT, 'mention-typing.png') })
  console.log('mention-typing.png saved')

  // 输入 @陈 过滤，应只剩陈默
  await inputA.fill('@陈')
  await pa.waitForTimeout(400)
  const filtered = await pa.content()
  console.log('输入 @陈 后陈默仍在候选:', filtered.includes('陈默'))
  await pa.screenshot({ path: path.join(OUT, 'mention-filter.png') })
  console.log('mention-filter.png saved')

  // 私聊（头像）
  await pa.getByRole('tab', { name: '好友' }).click()
  await pa.waitForTimeout(300)
  await pa.getByText('陈默', { exact: true }).first().click()
  await pa.waitForTimeout(600)
  await pa.screenshot({ path: path.join(OUT, 'private-chat.png') })
  console.log('private-chat.png saved')

  await browser.close()
}

main().catch((e) => {
  console.error('FAILED:', e)
  process.exit(1)
})
