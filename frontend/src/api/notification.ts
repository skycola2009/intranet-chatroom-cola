import request from './request'
import type { Notification } from '@/types'

export async function listNotificationsApi(limit = 50): Promise<Notification[]> {
  const { data } = await request.get<Notification[]>('/notifications', { params: { limit } })
  return data
}

export async function unreadCountApi(): Promise<number> {
  const { data } = await request.get<{ count: number }>('/notifications/unread')
  return data.count
}

export async function markReadApi(id: number) {
  await request.post('/notifications/read', { id })
}

export async function markAllReadApi() {
  await request.post('/notifications/read-all')
}
