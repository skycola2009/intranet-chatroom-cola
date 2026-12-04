// @提及 + 消息撤回冒烟测试
const PORT = process.env.WS_SMOKE_PORT || '18087'
const BASE = `http://127.0.0.1:${PORT}`
const WS = `ws://127.0.0.1:${PORT}/ws`

async function api(path, method, body, token) {
  const headers = {}
  if (body) headers['Content-Type'] = 'application/json'
  if (token) headers['Authorization'] = 'Bearer ' + token
  const res = await fetch(BASE + path, { method, headers, body: body ? JSON.stringify(body) : undefined })
  const text = await res.text()
  const data = text ? JSON.parse(text) : {}
  if (!res.ok) throw new Error(`${method} ${path} -> ${res.status}: ${JSON.stringify(data)}`)
  return data
}

function makeClient(token) {
  const ws = new WebSocket(`${WS}?token=${token}`)
  const queue = []
  const waiters = []
  ws.onmessage = (e) => {
    const msg = JSON.parse(e.data)
    const w = waiters.shift()
    if (w) w(msg)
    else queue.push(msg)
  }
  const open = new Promise((res, rej) => {
    ws.onopen = res
    ws.onerror = () => rej(new Error('ws 连接错误'))
  })
  const nextMsg = (timeout = 5000) =>
    new Promise((resolve, reject) => {
      if (queue.length) return resolve(queue.shift())
      const t = setTimeout(() => reject(new Error('等待消息超时')), timeout)
      waiters.push((m) => {
        clearTimeout(t)
        resolve(m)
      })
    })
  return { open, send: (o) => ws.send(JSON.stringify(o)), nextMsg, close: () => ws.close() }
}

async function waitForType(client, type, timeout = 5000) {
  const deadline = Date.now() + timeout
  while (Date.now() < deadline) {
    const m = await client.nextMsg(timeout)
    if (m.type === type) return m
    console.log('   (忽略)', m.type, JSON.stringify(m.data))
  }
  throw new Error('等待类型 ' + type + ' 超时')
}

async function reg(u) {
  const data = await api('/api/auth/register', 'POST', { username: u + '_' + Date.now(), nickname: u, password: '123456' })
  return { token: data.token, user: data.user }
}

async function main() {
  const a = await reg('alice')
  const b = await reg('bob')
  const group = await api('/api/groups', 'POST', { name: '测试群' }, a.token)
  await api('/api/groups/join', 'POST', { groupId: group.id }, b.token)

  const ca = makeClient(a.token)
  const cb = makeClient(b.token)
  await Promise.all([ca.open, cb.open])

  // alice 发群消息并 @bob
  ca.send({ type: 'group_message', data: { groupId: group.id, content: '@bob 你好', mentions: [b.user.id] } })

  const msg = await waitForType(cb, 'message')
  console.log('1) bob 收到群消息: ' + msg.data.content + ' (id=' + msg.data.id + ')')

  const notif = await waitForType(cb, 'notify')
  console.log('2) bob 收到@通知: ' + notif.data.title + ' | ' + notif.data.content)

  // 检查未读数
  const unread = await api('/api/notifications/unread', 'GET', null, b.token)
  console.log('3) bob 未读通知数: ' + unread.count)

  // alice 撤回该消息
  ca.send({ type: 'recall', data: { messageId: msg.data.id } })
  const recall = await waitForType(cb, 'recall')
  console.log('4) bob 收到撤回事件: messageId=' + recall.data.id)

  ca.close()
  cb.close()
  console.log('✅ @提及 + 撤回冒烟测试通过')
}

main().catch((e) => {
  console.error('❌ 测试失败:', e)
  process.exit(1)
})
