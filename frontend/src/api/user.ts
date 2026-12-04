import request from './request'
import type { User } from '@/types'

export async function searchUsersApi(q: string): Promise<User[]> {
  const { data } = await request.get<User[]>('/users/search', { params: { q } })
  return data
}
