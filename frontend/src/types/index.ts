export interface User {
  id: number
  username: string
  nickname: string
  avatar: string
  signature: string
  role: string
  status: string
  createdAt: number
  updatedAt: number
}

export interface Message {
  id: number
  type: string
  senderId: number
  targetId: number
  content: string
  contentType: string
  recalled: boolean
  createdAt: number
}

export interface FriendRequest {
  id: number
  fromUserId: number
  toUserId: number
  status: string
  message: string
  createdAt: number
  fromUser?: User
}

// WebSocket 服务端消息
export interface ServerMessage {
  type: string
  data: any
}
