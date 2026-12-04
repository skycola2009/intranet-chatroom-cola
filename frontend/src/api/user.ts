import request from './request'
import type { User } from '@/types'

export async function searchUsersApi(q: string): Promise<User[]> {
  const { data } = await request.get<User[]>('/users/search', { params: { q } })
  return data
}

export async function uploadAvatarApi(file: File): Promise<string> {
  const form = new FormData()
  form.append('avatar', file)
  const { data } = await request.post<{ avatar: string }>('/users/avatar', form)
  return data.avatar
}
