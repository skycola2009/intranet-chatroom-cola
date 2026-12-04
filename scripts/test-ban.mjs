// 测试：封禁后 WS 强制下线事件 + API 401 + 登录拒绝
const BASE = process.env.BASE || 'http://127.0.0.1:18099'

async function api(path, method, body, token) {
  const headers = {}
  if (body) headers['Content-Type'] = 'application/json'
  if (token) headers['Authorization'] = 'Bearer ' + token
  const res = await fetch(BASE + path, { method, headers, body: body ? JSON.stringify(body) : undefined })
  const text = await res.text()
  return { status: res.status, data: text ? JSON.parse(text) : {} }
}

async function main() {
  const uname = 'ban_a_' + Date.now()
  const a = await api('/api/auth/register', 'POST', { username: uname, nickname: 'Alice', password: '123456' })
  const idA = a.data.user.id
  const tokenA = a.data.token
  console.log('1) 注册 Alice id=' + idA)

  const ws = new WebSocket(BASE.replace('http', 'ws') + '/ws?token=' + tokenA)
  const received = []
  ws.onmessage = (e) => received.push(JSON.parse(e.data))
  await new Promise((res, rej) => {
    ws.onopen = res
    ws.onerror = () => rej(new Error('ws error'))
  })
  console.log('2) Alice WS 已连接')

  const admin = await api('/api/auth/login', 'POST', { username: 'admin', password: 'admin123' })
  const banRes = await api('/api/admin/users/' + idA + '/status', 'POST', { status: 'banned' }, admin.data.token)
  console.log('3) 管理员封禁 Alice: status=' + banRes.status)

  await new Promise((r) => setTimeout(r, 1200))
  console.log('4) Alice 收到 account_banned 事件:', received.some((m) => m.type === 'account_banned'))

  const me = await api('/api/users/me', 'GET', null, tokenA)
  console.log('5) 封禁后 Alice /me:', me.status, JSON.stringify(me.data))

  const login = await api('/api/auth/login', 'POST', { username: uname, password: '123456' })
  console.log('6) 封禁后登录:', login.status, JSON.stringify(login.data))

  ws.close()
}

main().catch((e) => {
  console.error('TEST FAILED:', e)
  process.exit(1)
})
