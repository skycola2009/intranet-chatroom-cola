import request from './request'
import type { Message } from '@/types'

export async function privateHistoryApi(peer: number, limit = 50): Promise<Message[]> {
  const { data } = await request.get<Message[]>('/messages/private', { params: { peer, limit } })
  return data
}

export async function groupHistoryApi(groupId: number, limit = 50): Promise<Message[]> {
  const { data } = await request.get<Message[]>('/messages/group', { params: { group: groupId, limit } })
  return data
}
