// 轻量 WebSocket 客户端：连接、消息分发、心跳、断线重连。
export type WSHandler = (msg: any) => void

export class ChatSocket {
  private ws: WebSocket | null = null
  private handlers: WSHandler[] = []
  private token: string
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null
  private heartbeatTimer: ReturnType<typeof setInterval> | null = null
  private closed = false

  constructor(token: string) {
    this.token = token
  }

  connect() {
    if (this.closed) return
    const proto = location.protocol === 'https:' ? 'wss' : 'ws'
    this.ws = new WebSocket(`${proto}://${location.host}/ws?token=${this.token}`)
    this.ws.onopen = () => this.startHeartbeat()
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
      this.scheduleReconnect()
    }
    this.ws.onerror = () => {
      // 出错会触发 onclose，统一走重连逻辑
    }
  }

  onMessage(h: WSHandler) {
    this.handlers.push(h)
  }

  send(obj: unknown) {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(obj))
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
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null
      this.connect()
    }, 3000)
  }
}
