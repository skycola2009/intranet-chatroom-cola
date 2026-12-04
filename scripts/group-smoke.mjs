// 群组冒烟测试：建群、加群、群聊、禁言、管理员、踢人、群历史
const PORT = process.env.WS_SMOKE_PORT || '18086'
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
  const c = await reg('carol')

  const group = await api('/api/groups', 'POST', { name: '测试群', description: 'test' }, a.token)
  const gid = group.id
  console.log('1) 建群: id=' + gid + ' name=' + group.name)

  await api('/api/groups/join', 'POST', { groupId: gid }, b.token)
  await api('/api/groups/join', 'POST', { groupId: gid }, c.token)
  console.log('2) bob/carol 已入群')

  const ca = makeClient(a.token)
  const cb = makeClient(b.token)
  await Promise.all([ca.open, cb.open])

  ca.send({ type: 'group_message', data: { groupId: gid, content: 'hello group', contentType: 'text' } })
  const m = await waitForType(cb, 'message')
  console.log('3) bob 收到群消息: type=' + m.data.type + ' content=' + m.data.content)

  await api(`/api/groups/${gid}/mute`, 'POST', { userId: b.user.id, duration: 60 }, a.token)
  console.log('4) alice 已禁言 bob 60 秒')

  cb.send({ type: 'group_message', data: { groupId: gid, content: 'i am muted', contentType: 'text' } })
  const err = await waitForType(cb, 'error')
  console.log('5) bob 发言被拦截: ' + err.data.message)

  await api(`/api/groups/${gid}/admin`, 'POST', { userId: b.user.id, set: true }, a.token)
  const members = await api(`/api/groups/${gid}/members`, 'GET', null, a.token)
  const bobMember = members.find((x) => x.userId === b.user.id)
  console.log('6) bob 角色: ' + bobMember.role)

  await api(`/api/groups/${gid}/kick`, 'POST', { userId: c.user.id }, a.token)
  const members2 = await api(`/api/groups/${gid}/members`, 'GET', null, a.token)
  console.log('7) 踢人后成员数: ' + members2.length)

  const hist = await api(`/api/messages/group?group=${gid}&limit=50`, 'GET', null, a.token)
  console.log('8) 群历史条数: ' + hist.length)

  ca.close()
  cb.close()
  console.log('✅ 群组冒烟测试通过')
}

main().catch((e) => {
  console.error('❌ 测试失败:', e)
  process.exit(1)
})
