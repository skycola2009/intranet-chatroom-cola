// 轻量 WebSocket 客户端：连接、消息分发、心跳、断线重连、发送队列。
export type WSHandler = (msg: any) => void
export type WSStatus = 'connecting' | 'open' | 'closed'

export class ChatSocket {
  private ws: WebSocket | null = null
  private handlers: WSHandler[] = []
  private statusHandlers: ((s: WSStatus) => void)[] = []
  private outgoing: unknown[] = []
  private token: string
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null
  private heartbeatTimer: ReturnType<typeof setInterval> | null = null
  private reconnectAttempts = 0
  private closed = false
  private status: WSStatus = 'closed'

  constructor(token: string) {
    this.token = token
  }

  connect() {
    if (this.closed) return
    this.setStatus('connecting')
    const proto = location.protocol === 'https:' ? 'wss' : 'ws'
    this.ws = new WebSocket(`${proto}://${location.host}/ws?token=${this.token}`)
    this.ws.onopen = () => {
      this.reconnectAttempts = 0
      this.setStatus('open')
      this.flush()
      this.startHeartbeat()
    }
    this.ws.onmessage = (e) => {
      try {
        const msg = JSON.parse(e.data)
        this.handlers.forEach((h) => h(msg))
      } catch {
        // 忽略无法解析的消息
      }
    }
    this.ws.onclose = () => {
      this.stopHeartbeat()
      this.setStatus('closed')
      this.scheduleReconnect()
    }
    this.ws.onerror = () => {
      // 出错会触发 onclose，统一走重连逻辑
    }
  }

  onMessage(h: WSHandler) {
    this.handlers.push(h)
  }

  onStatus(h: (s: WSStatus) => void) {
    this.statusHandlers.push(h)
    h(this.status)
  }

  send(obj: unknown) {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(obj))
    } else {
      // 连接未就绪时排队，连上后补发，避免消息被静默丢弃
      this.outgoing.push(obj)
    }
  }

  close() {
    this.closed = true
    this.stopHeartbeat()
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer)
      this.reconnectTimer = null
    }
    this.ws?.close()
  }

  private flush() {
    const queue = this.outgoing.splice(0)
    for (const obj of queue) this.send(obj)
  }

  private setStatus(s: WSStatus) {
    this.status = s
    this.statusHandlers.forEach((h) => h(s))
  }

  private startHeartbeat() {
    this.stopHeartbeat()
    this.heartbeatTimer = setInterval(() => this.send({ type: 'ping' }), 30000)
  }

  private stopHeartbeat() {
    if (this.heartbeatTimer) {
      clearInterval(this.heartbeatTimer)
      this.heartbeatTimer = null
    }
  }

  private scheduleReconnect() {
    if (this.closed || this.reconnectTimer) return
    const delay = Math.min(1000 * 2 ** this.reconnectAttempts, 15000)
    this.reconnectAttempts++
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null
      this.connect()
    }, delay)
  }
}
