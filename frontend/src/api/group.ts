import request from './request'
import type { Group, GroupMember } from '@/types'

export async function listMyGroupsApi(): Promise<Group[]> {
  const { data } = await request.get<Group[]>('/groups')
  return data
}

export async function createGroupApi(name: string, description: string): Promise<Group> {
  const { data } = await request.post<Group>('/groups', { name, description })
  return data
}

export async function joinGroupApi(groupId: number) {
  await request.post('/groups/join', { groupId })
}

export async function searchGroupsApi(q: string): Promise<Group[]> {
  const { data } = await request.get<Group[]>('/groups/search', { params: { q } })
  return data
}

export async function listGroupMembersApi(groupId: number): Promise<GroupMember[]> {
  const { data } = await request.get<GroupMember[]>(`/groups/${groupId}/members`)
  return data
}

export async function kickMemberApi(groupId: number, userId: number) {
  await request.post(`/groups/${groupId}/kick`, { userId })
}

export async function muteMemberApi(groupId: number, userId: number, duration: number) {
  await request.post(`/groups/${groupId}/mute`, { userId, duration })
}

export async function setGroupAdminApi(groupId: number, userId: number, set: boolean) {
  await request.post(`/groups/${groupId}/admin`, { userId, set })
}
