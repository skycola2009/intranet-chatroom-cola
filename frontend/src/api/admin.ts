import request from './request'
import type { User, Group, Message, AdminLog, DailyStat } from '@/types'

export interface AdminStats {
  users: number
  groups: number
  messages: number
  onlineUsers: number
  messageTrend: DailyStat[]
}

export interface AdminUser extends User {
  online: boolean
}

export interface Paged<T> {
  items: T[]
  total: number
}

export async function adminStatsApi(): Promise<AdminStats> {
  const { data } = await request.get<AdminStats>('/admin/stats')
  return data
}

export async function adminListUsersApi(params: { q?: string; offset?: number; limit?: number }): Promise<Paged<AdminUser>> {
  const { data } = await request.get<Paged<AdminUser>>('/admin/users', { params })
  return data
}

export async function adminSetUserStatusApi(id: number, status: string) {
  await request.post(`/admin/users/${id}/status`, { status })
}

export async function adminResetPasswordApi(id: number, password: string) {
  await request.post(`/admin/users/${id}/password`, { password })
}

export async function adminSetUserRoleApi(id: number, role: string) {
  await request.post(`/admin/users/${id}/role`, { role })
}

export async function adminDeleteUserApi(id: number) {
  await request.delete(`/admin/users/${id}`)
}

export async function adminListGroupsApi(params: { offset?: number; limit?: number }): Promise<Paged<Group>> {
  const { data } = await request.get<Paged<Group>>('/admin/groups', { params })
  return data
}

export async function adminDisbandGroupApi(id: number) {
  await request.post(`/admin/groups/${id}/disband`)
}

export async function adminListMessagesApi(params: { q?: string; offset?: number; limit?: number }): Promise<Paged<Message>> {
  const { data } = await request.get<Paged<Message>>('/admin/messages', { params })
  return data
}

export async function adminDeleteMessageApi(id: number) {
  await request.delete(`/admin/messages/${id}`)
}

export async function adminListLogsApi(limit = 50): Promise<AdminLog[]> {
  const { data } = await request.get<AdminLog[]>('/admin/logs', { params: { limit } })
  return data
}
