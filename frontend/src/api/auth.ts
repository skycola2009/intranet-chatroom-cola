import request from './request'
import type { User } from '@/types'

interface AuthResp {
  token: string
  user: User
}

export async function loginApi(username: string, password: string): Promise<AuthResp> {
  const { data } = await request.post<AuthResp>('/auth/login', { username, password })
  return data
}

export async function registerApi(username: string, nickname: string, password: string): Promise<AuthResp> {
  const { data } = await request.post<AuthResp>('/auth/register', { username, nickname, password })
  return data
}

export async function meApi(): Promise<User> {
  const { data } = await request.get<User>('/users/me')
  return data
}
