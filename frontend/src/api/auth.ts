import request from './request'
import type { User } from '@/types'

interface AuthResp {
  token: string
  user: User
}

export interface CaptchaResp {
  id: string
  image: string
}

export async function captchaApi(): Promise<CaptchaResp> {
  const { data } = await request.get<CaptchaResp>('/captcha')
  return data
}

export async function loginApi(
  username: string,
  password: string,
  captchaId?: string,
  captchaAnswer?: string
): Promise<AuthResp> {
  const { data } = await request.post<AuthResp>('/auth/login', {
    username,
    password,
    captchaId: captchaId || '',
    captchaAnswer: captchaAnswer || ''
  })
  return data
}

export async function registerApi(
  username: string,
  nickname: string,
  password: string,
  captchaId: string,
  captchaAnswer: string
): Promise<AuthResp> {
  const { data } = await request.post<AuthResp>('/auth/register', {
    username,
    nickname,
    password,
    captchaId,
    captchaAnswer
  })
  return data
}

export async function meApi(): Promise<User> {
  const { data } = await request.get<User>('/users/me')
  return data
}

export async function changePasswordApi(oldPassword: string, newPassword: string): Promise<void> {
  await request.post('/users/password', { oldPassword, newPassword })
}
