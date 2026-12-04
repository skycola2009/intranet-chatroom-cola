// WebSocket 冒烟测试：双用户注册、连接、私聊互通、历史记录
// 用法：先启动服务端，再运行 `node scripts/ws-smoke.mjs`
// 端口可通过环境变量 WS_SMOKE_PORT 指定，默认 18083
const PORT = process.env.WS_SMOKE_PORT || '18083'
const BASE = `http://127.0.0.1:${PORT}`
const WS = `ws://127.0.0.1:${PORT}/ws`

async function api(path, method, body, token) {
  const headers = {}
  if (body) headers['Content-Type'] = 'application/json'
  if (token) headers['Authorization'] = 'Bearer ' + token
  const res = await fetch(BASE + path, { method, headers, body: body ? JSON.stringify(body) : undefined })
  const text = await res.text()
  const data = text ? JSON.parse(text) : {}
  return { status: res.status, data }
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
  return {
    open,
    send: (obj) => ws.send(JSON.stringify(obj)),
    nextMsg,
    close: () => ws.close()
  }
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

async function main() {
  const u1 = 'alice_' + Date.now()
  const u2 = 'bob_' + Date.now()
  const r1 = await api('/api/auth/register', 'POST', { username: u1, nickname: 'Alice', password: '123456' })
  const r2 = await api('/api/auth/register', 'POST', { username: u2, nickname: 'Bob', password: '123456' })
  const id1 = r1.data.user.id
  const id2 = r2.data.user.id
  console.log('1) 注册:', u1, 'id=' + id1, '|', u2, 'id=' + id2)

  const c1 = makeClient(r1.data.token)
  const c2 = makeClient(r2.data.token)
  await Promise.all([c1.open, c2.open])
  console.log('2) WS 连接成功')

  const list = await waitForType(c1, 'online_list')
  console.log('3) 在线列表:', JSON.stringify(list.data))

  c1.send({ type: 'private_message', data: { to: id2, content: 'hello bob', contentType: 'text' } })

  const received = await waitForType(c2, 'message')
  console.log('4) bob 收到私聊: sender=' + received.data.senderId + ' content=' + received.data.content)

  const echo = await waitForType(c1, 'message')
  console.log('5) alice 回显: target=' + echo.data.targetId + ' content=' + echo.data.content)

  const hist = await api('/api/messages/private?peer=' + id2 + '&limit=50', 'GET', null, r1.data.token)
  console.log('6) 历史消息条数:', hist.data.length, '| 首条:', hist.data[0] && hist.data[0].content)

  c1.close()
  c2.close()
  console.log('✅ WebSocket 冒烟测试全部通过')
}

main().catch((e) => {
  console.error('❌ 测试失败:', e)
  process.exit(1)
})
