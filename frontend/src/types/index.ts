export interface User {
  id: number
  username: string
  nickname: string
  avatar: string
  signature: string
  role: string
  status: string
  isSystem: boolean
  lastLoginIp: string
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

export interface Group {
  id: number
  name: string
  avatar: string
  description: string
  ownerId: number
  announcement: string
  createdAt: number
}

export interface GroupMember {
  id: number
  groupId: number
  userId: number
  role: string
  mutedUntil: number
  joinedAt: number
  user?: User
}

export interface Notification {
  id: number
  userId: number
  type: string
  title: string
  content: string
  refId: number
  isRead: boolean
  createdAt: number
}

export interface AdminLog {
  id: number
  adminId: number
  action: string
  targetType: string
  targetId: number
  detail: string
  createdAt: number
}

export interface DailyStat {
  date: string
  count: number
}

// WebSocket 服务端消息
export interface ServerMessage {
  type: string
  data: any
}
